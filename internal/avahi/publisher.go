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
	busService          = "org.freedesktop.DBus"
	avahiService        = "org.freedesktop.Avahi"
	serverInterface     = avahiService + ".Server"
	entryGroupInterface = avahiService + ".EntryGroup"
	maxDynamicNames     = 256

	allInterfaces = int32(-1)
	allProtocols  = int32(-1)
	// No AVAHI_PUBLISH_UNIQUE flag: Avahi does no conflict check for a shared record.
	sharedRecord = uint32(0)
)

// ErrRecordsLost tells that the records are gone or point to an old host name.
// The publisher cannot repair them. A new publisher publishes them again.
var ErrRecordsLost = errors.New("the CNAME records are lost")

type cnameRegistration struct {
	group            dbus.BusObject
	lastUsedSequence uint64
}

type Publisher struct {
	busConn     *dbus.Conn
	avahiServer dbus.BusObject
	avahiOwner  string
	signals     chan *dbus.Signal

	fqdn        string
	targetRData []byte

	registrations     map[string]cnameRegistration
	registrationLimit int
	useSequence       uint64
}

// NewPublisher keeps explicit CNAME registrations until Close.
func NewPublisher() (*Publisher, error) {
	return newPublisher(0)
}

// NewDynamicPublisher keeps the 256 most recently used names. PublishCNAME can
// add an evicted name again.
func NewDynamicPublisher() (*Publisher, error) {
	return newPublisher(maxDynamicNames)
}

func newPublisher(registrationLimit int) (_ *Publisher, err error) {
	// ConnectSystemBus opens a private connection. When it closes, Avahi removes
	// all records of the publisher.
	busConn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("connect to system bus: %w", err)
	}
	defer func() {
		if err != nil {
			_ = busConn.Close()
		}
	}()

	// Subscribe before you read the host name, so that no later change is lost.
	err = errors.Join(
		busConn.AddMatchSignal(
			dbus.WithMatchSender(avahiService),
			dbus.WithMatchInterface(serverInterface),
			dbus.WithMatchMember("StateChanged"),
		),
		busConn.AddMatchSignal(
			dbus.WithMatchSender(busService),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, avahiService),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("subscribe to Avahi signals: %w", err)
	}
	signals := make(chan *dbus.Signal, 16)
	busConn.Signal(signals)

	avahiServer := busConn.Object(avahiService, "/")
	var avahiFQDN string
	err = avahiServer.Call(serverInterface+".GetHostNameFqdn", 0).Store(&avahiFQDN)
	if err != nil {
		return nil, fmt.Errorf("get FQDN from Avahi: %w", err)
	}

	// Any bus client can send a signal with the Avahi interface. Only the bus
	// sets the sender, so Watch accepts Avahi signals only from this name.
	var avahiOwner string
	err = busConn.BusObject().Call(busService+".GetNameOwner", 0, avahiService).Store(&avahiOwner)
	if err != nil {
		return nil, fmt.Errorf("get the bus name of Avahi: %w", err)
	}

	fqdn := dns.Fqdn(avahiFQDN)

	// CNAME RDATA is the target name in DNS wire format. An escape such as
	// \032 is one byte on the wire, so the packed name can be shorter.
	targetRData := make([]byte, len(fqdn)+1)
	n, err := dns.PackDomainName(fqdn, targetRData, 0, nil, false)
	if err != nil {
		return nil, fmt.Errorf("pack FQDN into RDATA: %w", err)
	}
	targetRData = targetRData[:n]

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

// FQDN is the host name of Avahi. All records point to it.
func (p *Publisher) FQDN() string {
	return p.fqdn
}

// Watch returns a copy of ctx. When the records are lost, Watch cancels the
// copy with ErrRecordsLost as the cause.
func (p *Publisher) Watch(ctx context.Context) context.Context {
	ctx, cancel := context.WithCancelCause(ctx)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case sig, ok := <-p.signals:
				if !ok {
					// The D-Bus library closes the channel when the connection closes.
					// Avahi then frees the groups of the connection.
					cancel(fmt.Errorf("%w: the D-Bus connection closed", ErrRecordsLost))
					return
				}
				if avahiChanged(sig, p.avahiOwner) {
					slog.Debug("Avahi changed", "signal", sig.Name, "body", sig.Body)
					cancel(fmt.Errorf("%w: Avahi restarted or changed the host name", ErrRecordsLost))
					return
				}
			}
		}
	}()
	return ctx
}

// WatchErr returns the cause if Watch ended ctx. If not, it returns nil.
func WatchErr(ctx context.Context) error {
	if err := context.Cause(ctx); errors.Is(err, ErrRecordsLost) {
		return err
	}
	return nil
}

// avahiChanged tells if sig starts a change that makes the records invalid. It
// ignores the signal that ends the change, so that a process that starts during
// the change does not stop again.
func avahiChanged(sig *dbus.Signal, avahiOwner string) bool {
	switch sig.Name {
	case serverInterface + ".StateChanged":
		// Avahi changes state only for a new host name or a name collision.
		const serverRunning = int32(2)
		return sig.Sender == avahiOwner && (len(sig.Body) == 0 || sig.Body[0] != serverRunning)
	case busService + ".NameOwnerChanged":
		// The body is name, old owner, new owner. No old owner: Avahi starts.
		return sig.Sender == busService && (len(sig.Body) < 2 || sig.Body[1] != "")
	}
	return false
}

// PublishCNAME adds a CNAME record for cname, or marks a known cname as used.
// A dynamic publisher then evicts the least recently used name above its limit.
// TTL controls client caching, not how long the record stays. Calls must be serial.
func (p *Publisher) PublishCNAME(cname string, ttl uint32) error {
	cname = dns.CanonicalName(cname)
	registration, exists := p.registrations[cname]
	if !exists {
		group, err := p.addGroup(cname, ttl)
		if err != nil {
			return fmt.Errorf("publish CNAME %s: %w", cname, err)
		}
		registration.group = group
		slog.Debug("published CNAME", "cname", cname, "ttl", ttl)
	}

	p.useSequence++
	registration.lastUsedSequence = p.useSequence
	p.registrations[cname] = registration

	// Evict after Avahi accepts the new name, so that a refused name does not
	// remove another name. The new name is the most recently used, so it stays.
	if p.registrationLimit > 0 && len(p.registrations) > p.registrationLimit {
		return p.evictLeastRecentlyUsed()
	}
	return nil
}

// addGroup publishes cname in its own entry group. Then a new or evicted name
// does not restart the registration of the other names.
func (p *Publisher) addGroup(cname string, ttl uint32) (dbus.BusObject, error) {
	var groupPath dbus.ObjectPath
	if err := p.avahiServer.Call(serverInterface+".EntryGroupNew", 0).Store(&groupPath); err != nil {
		return nil, fmt.Errorf("create entry group: %w", err)
	}
	group := p.busConn.Object(avahiService, groupPath)

	err := group.Call(
		entryGroupInterface+".AddRecord",
		0,
		allInterfaces,
		allProtocols,
		sharedRecord,
		cname,
		uint16(dns.ClassINET),
		dns.TypeCNAME,
		ttl,
		p.targetRData,
	).Err
	if err == nil {
		err = group.Call(entryGroupInterface+".Commit", 0).Err
	}
	if err != nil {
		if freeErr := group.Call(entryGroupInterface+".Free", 0).Err; freeErr != nil {
			slog.Debug("cannot free the group of a refused CNAME", "cname", cname, "error", freeErr)
		}
		return nil, err
	}
	return group, nil
}

// IsInvalidName tells if Avahi refused a name because it is not valid.
func IsInvalidName(err error) bool {
	dbusErr, ok := errors.AsType[dbus.Error](err)
	return ok && dbusErr.Name == avahiService+".InvalidDomainNameError"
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
		return fmt.Errorf("evict CNAME %s: %w", oldestName, err)
	}

	delete(p.registrations, oldestName)
	slog.Debug("evicted CNAME", "cname", oldestName, "count", len(p.registrations))
	return nil
}

func (p *Publisher) Close() {
	if err := p.busConn.Close(); err != nil {
		slog.Debug("cannot close D-Bus connection", "error", err)
	}
}
