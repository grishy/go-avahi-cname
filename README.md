<p align="center">
  <img src="./docs/logo_x3.png" width="350">
   <br />
   <strong>Status: </strong>Maintained
</p>

<p align="center">
  <img src="https://img.shields.io/github/v/tag/grishy/go-avahi-cname" alt="GitHub tag (with filter)">
  <img src="https://goreportcard.com/badge/github.com/grishy/go-avahi-cname" alt="Go Report Card">
  <img src="https://github.com/grishy/go-avahi-cname/actions/workflows/commit.yml/badge.svg" alt="Build Status">
</p>

## Quick start

Make all subdomains of this host point to this host, for example
`app.myhost.local` → `myhost.local`. Avahi must run on the host.

Docker:

```bash
docker run -d --restart unless-stopped --network host \
  --security-opt apparmor=unconfined \
  -v /var/run/dbus/system_bus_socket:/var/run/dbus/system_bus_socket \
  ghcr.io/grishy/go-avahi-cname:latest
```

Binary (download it from [Releases](https://github.com/grishy/go-avahi-cname/releases)):

```bash
./go-avahi-cname subdomain
```

Go:

```bash
go install github.com/grishy/go-avahi-cname/v3@latest
```

# What is go-avahi-cname?

go-avahi-cname publishes CNAME records for the local host over multicast DNS
(mDNS). It uses the **Avahi** daemon, which most Linux distributions include.
Other devices on the same network can then find the host by more names.

## Goals

- **✅ No dependencies** - It needs only the Avahi daemon.
- **✅ Small footprint**
- **✅ Support x86_64 and ARM**
- **✅ Install as binaries or containers**

## Used By

These projects use go-avahi-cname in production: [PlanktoScope](https://github.com/PlanktoScope/PlanktoScope) (scientific imaging platform), [openUC2](https://github.com/openUC2/rpi-imswitch-os) (open-source microscopy), and many small personal projects.

# How does it work?

The tool sends the records to the Avahi daemon over D-Bus. Avahi sends them
on the network. All records point to the host name that Avahi uses, for example
`myhost.local`. The tool has two commands.

## `subdomain`: answer queries for subdomains

![Architecture](./docs/arch_subdomain.excalidraw.svg)

The tool listens to mDNS queries on UDP port 5353 together with Avahi. When a
device asks for a subdomain of the host, for example `git.myhost.local`, the
tool publishes a CNAME record for that name. Avahi answers the next query, and
clients repeat a query that gets no answer.

```bash
./go-avahi-cname subdomain
```

- `--fqdn` sets the domain to watch. The default is the host name from Avahi.
- The tool keeps the **256 most recently queried names**. When it has 256
  names, a new name replaces the oldest one. The next query for a removed name
  publishes it again, possibly with a short delay.
- `--ttl` sets how long clients can keep a record in cache. It does not set how
  long the tool keeps a name.

## `cname`: publish the names that you give

![Architecture](./docs/arch_cname.excalidraw.svg)

```bash
./go-avahi-cname cname git photo.local. example.myhost.local.
```

This publishes three CNAME records that point to this host:

- `git.myhost.local.`: a name without a trailing dot gets the domain from `--fqdn`.
- `photo.local.`
- `example.myhost.local.`

The records stay until the tool stops. Every `--interval` seconds the tool
updates them in Avahi. Avahi resource limits apply. You can put options before
or after the names. Use `--` to stop option parsing.

## Options

| Option | Environment | Default | Command |
| --- | --- | --- | --- |
| `--ttl` | `TTL` | `600` | both |
| `--fqdn` | `FQDN` | host name from Avahi | both |
| `--interval` | `INTERVAL` | `300` | `cname` |
| `--debug`, `-d` | `DEBUG` | `false` | both |

`--ttl` and `--interval` are in seconds and must be greater than 0. Run
`go-avahi-cname <command> --help` for the full help.

# Installation

The tool stops when it gets an error that it cannot recover from, for example
when the D-Bus connection fails. Use a supervisor that starts it again: a Docker
restart policy or systemd. The tool does not need root.

## Container

Images for each version are in
[Packages](https://github.com/grishy/go-avahi-cname/pkgs/container/go-avahi-cname).
Give the container the host network and the D-Bus socket of the host. Use a
version tag instead of `latest` to control updates.

Docker Compose:

```yaml
services:
  go-avahi-cname:
    image: "ghcr.io/grishy/go-avahi-cname:latest"
    restart: unless-stopped
    network_mode: host
    security_opt:
      - apparmor=unconfined
    volumes:
      - "/var/run/dbus/system_bus_socket:/var/run/dbus/system_bus_socket"
```

Ansible:

```yaml
- name: go-avahi-cname | Start container
  community.docker.docker_container:
    name: "go-avahi-cname"
    image: "ghcr.io/grishy/go-avahi-cname:latest"
    restart_policy: unless-stopped
    network_mode: host
    security_opts:
      - apparmor=unconfined
    volumes:
      - "/var/run/dbus/system_bus_socket:/var/run/dbus/system_bus_socket"
```

On hosts with AppArmor, for example Ubuntu and Debian, the default Docker
profile blocks D-Bus ([#28](https://github.com/grishy/go-avahi-cname/issues/28)).
Then the container stops with the error "An AppArmor policy prevents this
sender". `apparmor=unconfined` removes this block. On hosts without AppArmor,
you can remove this option.

## Binary with systemd

Download the binary from [Releases](https://github.com/grishy/go-avahi-cname/releases)
to `/usr/local/bin/go-avahi-cname`. Create a system user for the tool:

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin go-avahi-cname
```

Then create `/etc/systemd/system/go-avahi-cname.service`:

```ini
[Unit]
Description=Publish mDNS CNAME records with Avahi
Requires=avahi-daemon.service
After=avahi-daemon.service

[Service]
ExecStart=/usr/local/bin/go-avahi-cname subdomain
Restart=on-failure
User=go-avahi-cname

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now go-avahi-cname
```

`Requires=` restarts the tool when Avahi restarts. Do not use `DynamicUser=yes`:
the D-Bus daemon of Debian and Ubuntu rejects such users.

## NixOS

nixpkgs has the package `go-avahi-cname`. Avahi on NixOS does not allow
publishing by default. Set `services.avahi.publish.enable = true` and
`services.avahi.publish.userServices = true`.

# Troubleshooting

Run the tool with `--debug` to see each step:

```bash
./go-avahi-cname --debug subdomain
```

Monitor the D-Bus messages between the tool and Avahi:

```bash
sudo busctl monitor org.freedesktop.Avahi
```

## Server: Avahi settings

These settings are in `/etc/avahi/avahi-daemon.conf`:

- **`disallow-other-stacks=yes`** blocks the `subdomain` command
  ([#41](https://github.com/grishy/go-avahi-cname/issues/41)). The tool cannot
  listen on port 5353 and stops with an error. Set it to `no` (the default).
- **`disable-user-service-publishing=yes`** makes Avahi refuse the records
  with the error "Not permitted". Set it to `no` (the default).

## Linux clients: names with more than two labels

`git.myhost.local` has three labels. The default nss-mdns setup on Linux does
not resolve such names ([#24](https://github.com/grishy/go-avahi-cname/issues/24)):
`mdns4_minimal` rejects all names with more than two labels
([nss-mdns](https://github.com/avahi/nss-mdns#etcmdnsallow)).

On the client, do these steps:

1. In `/etc/nsswitch.conf`, change the `hosts:` line to:

   ```
   hosts: files mdns [NOTFOUND=return] dns
   ```

2. Create `/etc/mdns.allow` with these two lines:

   ```
   .local.
   .local
   ```

## Windows clients

Windows 11 does not resolve the CNAME records
([#30](https://github.com/grishy/go-avahi-cname/issues/30)). Its mDNS client
does not use a CNAME record in the answer, and it does not send mDNS queries
for names with more than two labels. Use the host name, or use a DNS server.

## IPv6

The `subdomain` command listens only for IPv4 mDNS queries. If a client asks
only over IPv6, the tool does not see the query. Users report that this
Avahi setting helps ([#18](https://github.com/grishy/go-avahi-cname/issues/18)):
`use-ipv6=no`.

# Upgrade from v2

- The Go module path is now `github.com/grishy/go-avahi-cname/v3`. `go install`
  with `@latest` now installs the latest version.
- Logs and errors go to stderr, not stdout.
- `--version` prints one line.
- `--ttl 0` and `--interval 0` are errors.
- The `subdomain` command stops on a listener error. Before, it tried again
  every 5 seconds. Use a restart policy (see [Installation](#installation)).
- Release binaries are for Linux only. The macOS binaries did not work, because
  macOS has no Avahi.

# Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for the checks and the release steps.

# Source of inspiration

- [PythonPublishAlias](https://web.archive.org/web/20151016190620/http://www.avahi.org/wiki/Examples/PythonPublishAlias)
- [mdns-publisher](https://pypi.org/project/mdns-publisher/)
- [nfam/mdns-subdomain](https://github.com/nfam/mdns-subdomain)
