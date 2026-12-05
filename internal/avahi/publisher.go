package avahi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/godbus/dbus/v5"
	"github.com/miekg/dns"
)

const (
	avahiService        = "org.freedesktop.Avahi"
	serverInterface     = avahiService + ".Server"
	entryGroupInterface = avahiService + ".EntryGroup"
	publishUpdate       = uint32(64) // AVAHI_PUBLISH_UPDATE
	maxDynamicNames     = 256
)

// ErrAvahiChanged tells that Avahi restarted or changed its host name. Then the
// records are lost or point to the old name, and the publisher cannot repair them.
var ErrAvahiChanged = errors.New("the Avahi daemon restarted or changed the host name")

type cnameRegistration struct {
	group            dbus.BusObject
	lastUsedSequence uint64
}

type Publisher struct {
	busConn     *dbus.Conn
	avahiServer dbus.BusObject
	avahiOwner  string // The unique bus name of Avahi. Only it sends Avahi signals.
	signals     chan *dbus.Signal

	fqdn        string
	targetRData []byte

	registrations     map[string]cnameRegistration
	registrationLimit int // Zero means registrations persist until Close.
	useSequence       uint64
}

// NewPublisher keeps explicit CNAME registrations until Close.
func NewPublisher() (*Publisher, error) {
	return newPublisher(0)
}

// NewDynamicPublisher keeps the 256 most recently queried names registered.
// Evicted names can be registered again when another query arrives.
func NewDynamicPublisher() (*Publisher, error) {
	return newPublisher(maxDynamicNames)
}

func newPublisher(registrationLimit int) (*Publisher, error) {
	slog.Debug("creating new publisher")

	// Own the connection: closing it also releases every Avahi registration.
	busConn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to system bus: %w", err)
	}

	// Subscribe before the host name is read, so that no change is missed.
	// Avahi also sends the EntryGroup signals of this connection to it.
	err = errors.Join(
		busConn.AddMatchSignal(
			dbus.WithMatchSender(avahiService),
			dbus.WithMatchInterface(serverInterface),
			dbus.WithMatchMember("StateChanged"),
		),
		busConn.AddMatchSignal(
			dbus.WithMatchSender("org.freedesktop.DBus"),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, avahiService),
		),
	)
	if err != nil {
		_ = busConn.Close()
		return nil, fmt.Errorf("failed to subscribe to Avahi signals: %w", err)
	}
	signals := make(chan *dbus.Signal, 16)
	busConn.Signal(signals)

	avahiServer := busConn.Object(avahiService, "/")
	var avahiFQDN string
	err = avahiServer.Call(serverInterface+".GetHostNameFqdn", 0).Store(&avahiFQDN)
	if err != nil {
		_ = busConn.Close()
		return nil, fmt.Errorf("failed to get FQDN from Avahi: %w", err)
	}
	slog.Debug("got FQDN from Avahi", "fqdn", avahiFQDN)

	// Any bus client can send a signal with the Avahi interface. The bus sets
	// the sender, so the sender tells the real signals from the others.
	var avahiOwner string
	err = busConn.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, avahiService).Store(&avahiOwner)
	if err != nil {
		_ = busConn.Close()
		return nil, fmt.Errorf("failed to get the bus name of Avahi: %w", err)
	}

	fqdn := dns.Fqdn(avahiFQDN)

	// CNAME RDATA is the target name in DNS wire format. An escape such as
	// \032 is one byte on the wire, so the packed name can be shorter.
	targetRData := make([]byte, len(fqdn)+1)
	n, err := dns.PackDomainName(fqdn, targetRData, 0, nil, false)
	if err != nil {
		_ = busConn.Close()
		return nil, fmt.Errorf("failed to pack FQDN into RDATA: %w", err)
	}
	targetRData = targetRData[:n]

	slog.Debug("publisher created successfully", "fqdn", fqdn)

	return &Publisher{
		busConn:     busConn,
		avahiServer: avahiServer,
		avahiOwner:  avahiOwner,
		signals:     signals,

		fqdn:        fqdn,
		targetRData: targetRData,

		registrations:     make(map[string]cnameRegistration),
		registrationLimit: registrationLimit,
	}, nil
}

func (p *Publisher) Fqdn() string {
	return p.fqdn
}

// Watch returns a copy of ctx. When Avahi restarts or changes its host name,
// Watch cancels the copy with ErrAvahiChanged as the cause.
func (p *Publisher) Watch(ctx context.Context) context.Context {
	ctx, cancel := context.WithCancelCause(ctx)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case sig, ok := <-p.signals:
				if !ok {
					return // Close was called.
				}
				if avahiChanged(sig, p.avahiOwner) {
					slog.Debug("Avahi changed", "signal", sig.Name, "body", sig.Body)
					cancel(ErrAvahiChanged)
					return
				}
			}
		}
	}()
	return ctx
}

// ChangeErr returns ErrAvahiChanged if Watch ended ctx. Else it returns nil.
func ChangeErr(ctx context.Context) error {
	if err := context.Cause(ctx); errors.Is(err, ErrAvahiChanged) {
		return err
	}
	return nil
}

// IsInvalidName tells if Avahi refused a name because it is not valid.
func IsInvalidName(err error) bool {
	var dbusErr dbus.Error
	return errors.As(err, &dbusErr) && dbusErr.Name == "org.freedesktop.Avahi.InvalidDomainNameError"
}

// avahiChanged tells if sig starts a change that makes the registrations invalid.
// The signal that ends the change is ignored, so that a new process that starts
// during the change does not stop again.
func avahiChanged(sig *dbus.Signal, avahiOwner string) bool {
	switch sig.Name {
	case serverInterface + ".StateChanged":
		// Avahi changes state only for a new host name or a name collision.
		const serverRunning = int32(2)
		return sig.Sender == avahiOwner && (len(sig.Body) == 0 || sig.Body[0] != serverRunning)
	case "org.freedesktop.DBus.NameOwnerChanged":
		// The body is name, old owner, new owner. No old owner: Avahi starts.
		return sig.Sender == "org.freedesktop.DBus" && (len(sig.Body) < 2 || sig.Body[1] != "")
	}
	return false
}

// PublishCNAME adds a CNAME record for cname, or updates it. A dynamic
// publisher evicts the least recently used name at its limit; explicit names
// stay until Close. TTL controls client caching, not how long the record stays.
// Calls must be serial.
func (p *Publisher) PublishCNAME(cname string, ttl uint32) error {
	slog.Debug("publishing CNAME", "cname", cname, "ttl", ttl)
	if ttl == 0 {
		return errors.New("CNAME TTL must be greater than zero")
	}
	if _, valid := dns.IsDomainName(cname); !valid {
		return fmt.Errorf("invalid CNAME: %q", cname)
	}

	cname = dns.CanonicalName(cname)
	registration, exists := p.registrations[cname]
	flags := publishUpdate

	if !exists {
		// A new name gets its own group so it cannot interrupt another
		// name's registration. Reset/Commit on every query can starve Avahi.
		var groupPath dbus.ObjectPath
		if err := p.avahiServer.Call(serverInterface+".EntryGroupNew", 0).Store(&groupPath); err != nil {
			return fmt.Errorf("failed to create entry group for %s: %w", cname, err)
		}

		registration.group = p.busConn.Object(avahiService, groupPath)
		flags = 0
	}

	err := registration.group.Call(
		entryGroupInterface+".AddRecord",
		0,
		int32(-1), // All interfaces.
		int32(-1), // Both IP protocols.
		flags,
		cname,
		uint16(dns.ClassINET),
		dns.TypeCNAME,
		ttl,
		p.targetRData,
	).Err

	if err == nil && !exists {
		// UPDATE works without another Commit on an existing group.
		err = registration.group.Call(entryGroupInterface+".Commit", 0).Err
	}

	if err != nil {
		if !exists {
			if freeErr := registration.group.Call(entryGroupInterface+".Free", 0).Err; freeErr != nil {
				slog.Debug("failed to free rejected CNAME", "cname", cname, "error", freeErr)
			}
		}
		return fmt.Errorf("failed to publish CNAME %s: %w", cname, err)
	}

	p.useSequence++
	registration.lastUsedSequence = p.useSequence
	p.registrations[cname] = registration

	if !exists {
		slog.Debug("registered CNAME", "cname", cname, "count", len(p.registrations))
	}

	// Evict only after Avahi accepts the new name, so a refused name keeps the
	// others. The new name is the most recently used, so it stays.
	if p.registrationLimit > 0 && len(p.registrations) > p.registrationLimit {
		return p.evictLeastRecentlyUsed()
	}
	return nil
}

func (p *Publisher) evictLeastRecentlyUsed() error {
	// A scan is fast enough for 256 names. Use an LRU list only for a much higher limit.
	var oldestName string
	for name, registration := range p.registrations {
		if oldestName == "" || registration.lastUsedSequence < p.registrations[oldestName].lastUsedSequence {
			oldestName = name
		}
	}

	if err := p.registrations[oldestName].group.Call(entryGroupInterface+".Free", 0).Err; err != nil {
		return fmt.Errorf("failed to evict CNAME %s: %w", oldestName, err)
	}

	delete(p.registrations, oldestName)
	slog.Debug("evicted CNAME", "cname", oldestName, "count", len(p.registrations))
	return nil
}

func (p *Publisher) Close() {
	slog.Debug("closing publisher")

	if err := p.busConn.Close(); err != nil {
		slog.Debug("failed to close D-Bus connection", "error", err)
	}
}
