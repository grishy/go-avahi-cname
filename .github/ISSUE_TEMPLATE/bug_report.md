---
name: Bug report
about: Report a problem with go-avahi-cname
title: ''
labels: ''
assignees: grishy

---

Search the [existing issues](https://github.com/grishy/go-avahi-cname/issues?q=) first.

**Problem**
Describe what you expect and what occurs.

**Steps to reproduce**
1. Start go-avahi-cname with: `...`
2. On the client, run: `...`

**Server (runs go-avahi-cname)**
- `go-avahi-cname --version`:
- Binary or Docker image:
- OS and distribution:
- Avahi version (`avahi-daemon --version`):

**Client (sends the mDNS query)**
- OS and version:
- Command that fails (for example, `ping name.host.local`):

**Network**
Tell how the server and the client connect (same LAN, VLAN, Wi-Fi, VM).

**Logs**
Start go-avahi-cname with `--debug` and attach the full log.

**Network capture (optional)**
On the server, run `sudo tcpdump -i any udp port 5353 -w mdns.pcap` and attach `mdns.pcap`.
