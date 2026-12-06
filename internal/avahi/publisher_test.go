package avahi

import (
	"errors"
	"fmt"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestAvahiChanged(t *testing.T) {
	const (
		serverRegistering = int32(1)
		serverRunning     = int32(2)
		serverCollision   = int32(3)
		groupEstablished  = int32(2)
		avahiOwner        = ":1.2"
		bus               = "org.freedesktop.DBus"
	)
	tests := []struct {
		name string
		sig  *dbus.Signal
		want bool
	}{
		{
			name: "host name changes",
			sig: &dbus.Signal{
				Sender: avahiOwner,
				Name:   serverInterface + ".StateChanged",
				Body:   []any{serverRegistering, ""},
			},
			want: true,
		},
		{
			name: "host name collision",
			sig: &dbus.Signal{
				Sender: avahiOwner,
				Name:   serverInterface + ".StateChanged",
				Body:   []any{serverCollision, ""},
			},
			want: true,
		},
		{
			name: "Avahi stops or restarts",
			sig: &dbus.Signal{
				Sender: bus,
				Name:   "org.freedesktop.DBus.NameOwnerChanged",
				Body:   []any{avahiService, ":1.5", ""},
			},
			want: true,
		},
		{
			name: "host name change ends",
			sig: &dbus.Signal{
				Sender: avahiOwner,
				Name:   serverInterface + ".StateChanged",
				Body:   []any{serverRunning, ""},
			},
			want: false,
		},
		{
			name: "Avahi starts",
			sig: &dbus.Signal{
				Sender: bus,
				Name:   "org.freedesktop.DBus.NameOwnerChanged",
				Body:   []any{avahiService, "", ":1.6"},
			},
			want: false,
		},
		{
			name: "own entry group is established",
			sig: &dbus.Signal{
				Sender: avahiOwner,
				Name:   entryGroupInterface + ".StateChanged",
				Body:   []any{groupEstablished, ""},
			},
			want: false,
		},
		{
			name: "other client sends Avahi state",
			sig: &dbus.Signal{
				Sender: ":1.9",
				Name:   serverInterface + ".StateChanged",
				Body:   []any{serverCollision, ""},
			},
			want: false,
		},
		{
			name: "other client sends owner change",
			sig: &dbus.Signal{
				Sender: ":1.9",
				Name:   "org.freedesktop.DBus.NameOwnerChanged",
				Body:   []any{avahiService, ":1.5", ""},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := avahiChanged(tt.sig, avahiOwner); got != tt.want {
				t.Errorf("avahiChanged() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsInvalidName(t *testing.T) {
	invalidName := dbus.Error{Name: "org.freedesktop.Avahi.InvalidDomainNameError"}
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "invalid name", err: fmt.Errorf("publish: %w", invalidName), want: true},
		{name: "other Avahi error", err: dbus.Error{Name: "org.freedesktop.Avahi.NotPermittedError"}, want: false},
		{name: "other error", err: errors.New("connection closed"), want: false},
		{name: "no error", err: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsInvalidName(tt.err); got != tt.want {
				t.Errorf("IsInvalidName() = %v, want %v", got, tt.want)
			}
		})
	}
}
