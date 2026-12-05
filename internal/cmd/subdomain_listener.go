package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"syscall"
	"time"

	"golang.org/x/net/ipv4"
)

const multicastRejoinInterval = 60 * time.Second

var mdnsGroup = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// listenMDNS opens a UDP socket for the IPv4 mDNS group. The socket shares
// port 5353 with avahi-daemon. It joins the group on all interfaces and joins
// again each minute until ctx ends. Thus it continues to receive queries
// after network changes, for example a Wi-Fi reconnect.
func listenMDNS(ctx context.Context) (*net.UDPConn, error) {
	conn, err := net.ListenMulticastUDP("udp4", nil, mdnsGroup)
	if errors.Is(err, syscall.EADDRINUSE) {
		return nil, fmt.Errorf("listen on UDP port 5353: %w "+
			"(Avahi must share the port: set disallow-other-stacks=no in avahi-daemon.conf; "+
			"on FreeBSD, also run the tool as the Avahi user)", err)
	}
	if err != nil {
		return nil, fmt.Errorf("listen on UDP port 5353: %w", err)
	}

	pc := ipv4.NewPacketConn(conn)
	if err = pc.SetMulticastLoopback(true); err != nil {
		slog.Debug("failed to set multicast loopback", "error", err)
	}

	joinMulticastAllInterfaces(pc)
	go func() {
		ticker := time.NewTicker(multicastRejoinInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				joinMulticastAllInterfaces(pc)
			case <-ctx.Done():
				return
			}
		}
	}()

	return conn, nil
}

func joinMulticastAllInterfaces(pc *ipv4.PacketConn) {
	ifaces, err := net.Interfaces()
	if err != nil {
		slog.Warn("failed to list network interfaces", "error", err)
		return
	}

	joined := 0
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagMulticast == 0 {
			continue
		}

		err = pc.JoinGroup(&iface, mdnsGroup)
		switch {
		case err == nil:
			slog.Debug("joined multicast group", "interface", iface.Name)
		case errors.Is(err, syscall.EADDRINUSE):
			// The socket is already in the group on this interface.
		default:
			slog.Debug("failed to join multicast group", "interface", iface.Name, "error", err)
			continue
		}
		joined++
	}

	if joined == 0 {
		slog.Warn("no interface joined the mDNS multicast group")
	}
}
