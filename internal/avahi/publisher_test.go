package avahi

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestAvahiChanged(t *testing.T) {
	const (
		serverRegistering = int32(1)
		serverCollision   = int32(3)
		groupEstablished  = int32(2)
	)
	tests := []struct {
		name string
		sig  *dbus.Signal
		want bool
	}{
		{
			name: "host name changes",
			sig:  &dbus.Signal{Name: serverInterface + ".StateChanged", Body: []any{serverRegistering, ""}},
			want: true,
		},
		{
			name: "host name collision",
			sig:  &dbus.Signal{Name: serverInterface + ".StateChanged", Body: []any{serverCollision, ""}},
			want: true,
		},
		{
			name: "Avahi stops or restarts",
			sig: &dbus.Signal{
				Name: "org.freedesktop.DBus.NameOwnerChanged",
				Body: []any{avahiService, ":1.5", ""},
			},
			want: true,
		},
		{
			name: "host name change ends",
			sig:  &dbus.Signal{Name: serverInterface + ".StateChanged", Body: []any{int32(2), ""}},
			want: false,
		},
		{
			name: "Avahi starts",
			sig: &dbus.Signal{
				Name: "org.freedesktop.DBus.NameOwnerChanged",
				Body: []any{avahiService, "", ":1.6"},
			},
			want: false,
		},
		{
			name: "own entry group is established",
			sig:  &dbus.Signal{Name: entryGroupInterface + ".StateChanged", Body: []any{groupEstablished, ""}},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := avahiChanged(tt.sig); got != tt.want {
				t.Errorf("avahiChanged() = %v, want %v", got, tt.want)
			}
		})
	}
}
