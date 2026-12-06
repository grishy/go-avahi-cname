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

# go-avahi-cname

**Give your Linux machine more names on the local network.**

Your machine is `myhost.local`. With go-avahi-cname, `git.myhost.local`,
`photos.myhost.local` and any other subdomain go to it too. You do not need a
DNS server or router settings, only Avahi, which your machine probably has
already.

```text
git.myhost.local    ─┐
photos.myhost.local ─┼──► myhost.local ──► 192.168.1.10
any.myhost.local    ─┘
```

## Quick start

```bash
docker run -d --name go-avahi-cname --restart unless-stopped --network host \
  --security-opt apparmor=unconfined \
  -v /var/run/dbus/system_bus_socket:/var/run/dbus/system_bus_socket \
  ghcr.io/grishy/go-avahi-cname:latest
```

Then, on a Mac in the same network, try any name. `myhost` is the output of
`hostname` on the machine.

```bash
ping hello.myhost.local
```

Avahi must run on the machine: `systemctl is-active avahi-daemon` shows
`active`. Raspberry Pi OS and the desktop versions of Ubuntu and Debian include
it.

## Why

A small home server often runs many services: Git, a photo gallery, a
dashboard. A reverse proxy such as Caddy, Traefik or nginx can send each name to
its service, but first each service needs a name. go-avahi-cname gives these
names. Each name is an alias (a CNAME record) of the machine, and Avahi tells
the network about it with multicast DNS (mDNS).

With [Caddy](https://caddyserver.com/docs/caddyfile), for example:

```caddy
http://git.myhost.local {
	reverse_proxy localhost:3000
}

http://photos.myhost.local {
	reverse_proxy localhost:2342
}
```

- ✅ **Every subdomain works.** You do not keep a list of names.
- ✅ **Or only your names**, also outside your host name, as `photos.local`.
- ✅ **Small.** One static binary of about 8 MB. No root, no DNS server.
- ✅ **x86 and ARM**, from a Raspberry Pi Zero to a server. Linux and FreeBSD.
- ✅ **Docker, systemd, FreeBSD rc.d, NixOS** or `go install`.

## Used by

- [openUC2](https://github.com/openUC2/os-rpi): open-source microscopes on
  Raspberry Pi.
- [nixpkgs](https://github.com/NixOS/nixpkgs/blob/master/pkgs/by-name/go/go-avahi-cname/package.nix):
  the package `go-avahi-cname`.
- Many home labs: Ansible roles, NixOS configurations and Raspberry Pi setups
  ([search on GitHub](https://github.com/search?q=go-avahi-cname&type=code)).

Do you use it too? Tell me in an issue, and I will add your project.

## Which devices find the names

| Device  | Result                                                                    |
| ------- | ------------------------------------------------------------------------- |
| macOS   | Finds all names. No setup.                                                |
| Linux   | Finds `photos.local` with no setup. For `git.myhost.local`, see [below](#linux-finds-photoslocal-but-not-gitmyhostlocal). |
| Windows | Does not find the names. See [below](#windows-does-not-find-the-names).   |
| iPhone  | Safari finds `git.myhost.local`, also on iPad ([#25](https://github.com/grishy/go-avahi-cname/issues/25)). |
| Android | Not tested yet. Please tell me in an issue.                               |

## Two modes

### `subdomain`: all subdomains (default)

I think you want this one. It is the default command of the Docker image.

![Architecture of the subdomain mode](./docs/arch_subdomain.excalidraw.svg)

```bash
go-avahi-cname subdomain
```

The tool listens to mDNS questions together with Avahi. When a device asks for
a name that ends with your host name, for example `git.myhost.local`, the tool
gives Avahi the alias, and Avahi answers. The first question for a new name can
stay without an answer; the device asks again after a short time.

The tool keeps the 256 names that devices asked for most recently. A new name
replaces the oldest one, and the old name comes back when a device asks again.

### `cname`: only the names that you give

![Architecture of the cname mode](./docs/arch_cname.excalidraw.svg)

```bash
go-avahi-cname cname git photos.local.
```

- `git` becomes `git.myhost.local`. The tool adds your host name to each name
  that does not end with a dot.
- `photos.local.` ends with a dot, so the tool uses it as it is. Without the
  dot, it would become `photos.local.myhost.local`.

The names stay until the tool stops.

## Options

| Option          | Environment | Default              | Meaning                                                    |
| --------------- | ----------- | -------------------- | ---------------------------------------------------------- |
| `--ttl`         | `TTL`       | `600`                | Seconds that clients can keep a record in their cache      |
| `--fqdn`        | `FQDN`      | host name from Avahi | Domain for the names, for example `lab.local`. The names still point to the host |
| `--debug`, `-d` | `DEBUG`     | `false`              | Show each step in the log                                  |

Run `go-avahi-cname <command> --help` for all details.

## Installation

The tool stops when it cannot continue correctly, for example when Avahi
restarts or changes the host name. Then Docker, systemd or NixOS starts it
again, and it continues with the correct name. All examples below do this.

### Docker

The [Quick start](#quick-start) command has these options:

- `--network host`: the tool must see the mDNS traffic of the host.
- `-v /var/run/dbus/system_bus_socket:...`: the tool talks to Avahi on the host
  through D-Bus.
- `--security-opt apparmor=unconfined`: on Ubuntu, the default AppArmor profile
  of Docker blocks D-Bus
  ([#28](https://github.com/grishy/go-avahi-cname/issues/28)). On other hosts,
  you can remove it.
- `--restart unless-stopped`: Docker starts the tool again after it stops.

For the `cname` mode, add the command and the names after the image name:
`ghcr.io/grishy/go-avahi-cname:latest cname git photos`. Use a
[version tag](https://github.com/grishy/go-avahi-cname/pkgs/container/go-avahi-cname)
instead of `latest` if you want to control updates.

<details>
<summary>Docker Compose</summary>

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

</details>

<details>
<summary>Ansible</summary>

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

</details>

### Binary with systemd

<details>
<summary>Steps</summary>

Download the binary for your machine from
[Releases](https://github.com/grishy/go-avahi-cname/releases) to
`/usr/local/bin/go-avahi-cname`. Create a system user for the tool:

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin go-avahi-cname
```

Then create `/etc/systemd/system/go-avahi-cname.service`:

```ini
[Unit]
Description=Publish mDNS CNAME records with Avahi
Wants=avahi-daemon.service
After=avahi-daemon.service

[Service]
ExecStart=/usr/local/bin/go-avahi-cname subdomain
Restart=on-failure
RestartSec=5
User=go-avahi-cname

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now go-avahi-cname
```

Use `Wants=`, not `Requires=`. With `Requires=`, systemd does not start the
tool again after Avahi fails to start. Do not use `DynamicUser=yes`: the D-Bus
daemon of Debian and Ubuntu rejects such users.

</details>

### FreeBSD

<details>
<summary>Steps</summary>

Run these commands as root. Install and start Avahi:

```sh
pkg install avahi-app
sysrc dbus_enable=YES avahi_daemon_enable=YES
service dbus start
service avahi-daemon start
```

Download the FreeBSD binary from
[Releases](https://github.com/grishy/go-avahi-cname/releases) to
`/usr/local/bin/go-avahi-cname`. Then create
`/usr/local/etc/rc.d/go_avahi_cname`:

```sh
#!/bin/sh

# PROVIDE: go_avahi_cname
# REQUIRE: avahi_daemon
# KEYWORD: shutdown

. /etc/rc.subr

name=go_avahi_cname
rcvar=go_avahi_cname_enable
load_rc_config $name
: ${go_avahi_cname_enable:=NO}
: ${go_avahi_cname_args:=subdomain}

pidfile=/var/run/${name}.pid
command=/usr/sbin/daemon
command_args="-r -R 5 -u avahi -S -T ${name} -P ${pidfile} /usr/local/bin/go-avahi-cname ${go_avahi_cname_args}"

run_rc_command "$1"
```

```sh
chmod 0555 /usr/local/etc/rc.d/go_avahi_cname
sysrc go_avahi_cname_enable=YES
service go_avahi_cname start
```

`daemon -r` starts the tool again after it stops. The tool runs as the user
`avahi`, because FreeBSD lets only the same user or root share port 5353 with
Avahi. The log is in `/var/log/messages`. For the `cname` mode, set the
command and the names, and restart the service:

```sh
sysrc go_avahi_cname_args="cname git photos"
service go_avahi_cname restart
```

</details>

### Nix and NixOS

nixpkgs has the package `go-avahi-cname`. The flake of this repository has the
newest version. Try it without installation:

```bash
nix run github:grishy/go-avahi-cname -- --help
```

<details>
<summary>NixOS service</summary>

Add this to your configuration (NixOS 26.11 or later):

```nix
{ pkgs, ... }:
{
  services.avahi = {
    enable = true;
    # Publish the host address, and let other programs publish records.
    settings.publish = {
      disable-publishing = false;
      disable-user-service-publishing = false;
      publish-addresses = true;
    };
  };

  systemd.services.go-avahi-cname = {
    description = "Publish mDNS CNAME records with Avahi";
    wants = [ "avahi-daemon.service" ];
    after = [ "avahi-daemon.service" ];
    wantedBy = [ "multi-user.target" ];
    serviceConfig = {
      ExecStart = "${pkgs.go-avahi-cname}/bin/go-avahi-cname subdomain";
      Restart = "on-failure";
      RestartSec = 5;
      # The default D-Bus broker of NixOS accepts dynamic users.
      DynamicUser = true;
    };
  };
}
```

NixOS 26.11 has version 2.7.0 of the package. For version 3, add this
repository as the flake input `go-avahi-cname`, and use this package:

```nix
inputs.go-avahi-cname.packages.${pkgs.stdenv.hostPlatform.system}.default
```

A NixOS module for nixpkgs is in review:
[nixpkgs#489685](https://github.com/NixOS/nixpkgs/pull/489685).

</details>

### Go

```bash
go install github.com/grishy/go-avahi-cname/v3@latest
```

## Troubleshooting

First, look at the log: `docker logs go-avahi-cname`, or
`journalctl -u go-avahi-cname`. Add `--debug` before the command to see each
step: `go-avahi-cname --debug subdomain`.

### No device finds the names

- **The log says `listen on UDP port 5353: ... address already in use`.** Avahi
  does not share the port. In `/etc/avahi/avahi-daemon.conf`, set
  `disallow-other-stacks=no`
  ([#41](https://github.com/grishy/go-avahi-cname/issues/41)).
- **The log says `Not permitted`.** In the same file, set
  `disable-user-service-publishing=no`.
- **The client asks only over IPv6.** The `subdomain` mode sees only IPv4
  questions. Users report that `use-ipv6=no` in the same file helps
  ([#18](https://github.com/grishy/go-avahi-cname/issues/18)).

Restart Avahi after a change: `sudo systemctl restart avahi-daemon`.

### Linux finds `photos.local`, but not `git.myhost.local`

The default nss-mdns settings do not find names with more than two parts
([#24](https://github.com/grishy/go-avahi-cname/issues/24),
[nss-mdns](https://github.com/avahi/nss-mdns#etcmdnsallow)). On the client, do
these two steps:

1. In `/etc/nsswitch.conf`, change the `hosts:` line to:

   ```
   hosts: files mdns [NOTFOUND=return] dns
   ```

2. Create `/etc/mdns.allow` with these two lines:

   ```
   .local.
   .local
   ```

### A name opens the wrong device

Two devices publish the same name, for example `photos.local`. Then a client
gets two answers and uses one of them. Publish each name on one device only. In
the `subdomain` mode, the names on two hosts are different:
`photos.host1.local` and `photos.host2.local`.

### Windows does not find the names

This is a limit of Windows 11
([#30](https://github.com/grishy/go-avahi-cname/issues/30)). Its mDNS client
does not use an alias (CNAME record), and it does not ask for names with more
than two parts. On Windows, use the host name, or add the names to the DNS
server of your network.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for the checks and the release steps.

## Source of inspiration

- [PythonPublishAlias](https://web.archive.org/web/20151016190620/http://www.avahi.org/wiki/Examples/PythonPublishAlias)
- [mdns-publisher](https://pypi.org/project/mdns-publisher/)
- [nfam/mdns-subdomain](https://github.com/nfam/mdns-subdomain)

## Logo

A mix of the Go Gopher and the Avahi logo.

## License

© 2026 [Sergei G.](https://github.com/grishy)  
This project is [MIT](./LICENSE) licensed.

<p align="center">
  <sub>Built with ❤️ for data ownership, local-first, and open-source</sub>
</p>
