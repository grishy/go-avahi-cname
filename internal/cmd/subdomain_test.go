package cmd

import (
	"slices"
	"testing"

	"github.com/miekg/dns"
)

func TestMatchingQuestionNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fqdn     string
		question []dns.Question
		want     []string
	}{
		{
			name: "matching subdomain is returned",
			fqdn: "lab.local.",
			question: []dns.Question{
				{Name: "test.lab.local.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{"test.lab.local."},
		},
		{
			name: "non-matching domain is excluded",
			fqdn: "lab.local.",
			question: []dns.Question{
				{Name: "other.example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{},
		},
		{
			name: "mixed case still matches",
			fqdn: "lab.local.",
			question: []dns.Question{
				{Name: "Test.Lab.LOCAL.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{"Test.Lab.LOCAL."},
		},
		{
			name: "exact fqdn is not a subdomain",
			fqdn: "lab.local.",
			question: []dns.Question{
				// "lab.local." does not have a subdomain prefix before the
				// suffix ".lab.local.", so it must not match.
				{Name: "lab.local.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{},
		},
		{
			name: "multiple questions with mixed matches",
			fqdn: "lab.local.",
			question: []dns.Question{
				{Name: "yes.lab.local.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
				{Name: "no.example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
				{Name: "also.lab.local.", Qtype: dns.TypeAAAA, Qclass: dns.ClassINET},
			},
			want: []string{"yes.lab.local.", "also.lab.local."},
		},
		{
			name:     "empty question list",
			fqdn:     "lab.local.",
			question: []dns.Question{},
			want:     []string{},
		},
		{
			name: "deep subdomain matches",
			fqdn: "lab.local.",
			question: []dns.Question{
				{Name: "a.b.c.lab.local.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{"a.b.c.lab.local."},
		},
		{
			name: "fqdn without the trailing dot matches",
			fqdn: "lab.local",
			question: []dns.Question{
				{Name: "svc.lab.local.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{"svc.lab.local."},
		},
		{
			name: "fqdn with upper case letters matches lower case question",
			fqdn: "Lab.Local.",
			question: []dns.Question{
				{Name: "svc.lab.local.", Qtype: dns.TypeA, Qclass: dns.ClassINET},
			},
			want: []string{"svc.lab.local."},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := matchingQuestionNames(tt.fqdn, tt.question)

			if !slices.Equal(got, tt.want) {
				t.Errorf("matchingQuestionNames(%q) = %q, want %q", tt.fqdn, got, tt.want)
			}
		})
	}
}
