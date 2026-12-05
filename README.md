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

Open `http://git.myhost.local`, `http://photos.myhost.local` or any other name
from your laptop. You do not need a DNS server or router settings.

## Why

Many Linux machines already have a name on the local network, for example
`myhost.local`. The Avahi daemon publishes this name with multicast DNS (mDNS),
and other devices find the machine by this name.

But one machine often runs many services: Git, a photo gallery, a dashboard.
A reverse proxy such as Caddy, Traefik or nginx can send each request to the
correct service, but it needs a different name for each service.

go-avahi-cname gives the machine these names. Each name is an alias (a CNAME
record) of the machine name:

```text
git.myhost.local    ─┐
photos.myhost.local ─┼──► myhost.local ──► 192.168.1.10
any.myhost.local    ─┘
```

## Features

- **Every subdomain works at once.** The tool answers for each name that ends
  with your host name. You do not keep a list of names.
- **Or only the names that you give.** These names can also be outside your
  host name, for example `photos.local`.
- **Uses the Avahi that you already have.** The tool gives the names to Avahi.
  It does not replace Avahi, and it does not run a DNS server.
- **Small.** One static binary of approximately 8 MB. It needs only Avahi. The
  container image contains only this binary.
- **No root.** The binary and the container run as a normal user.
- **Correct after changes.** When Avahi restarts or changes the host name, the
  tool exits. Docker or systemd starts it again, and it continues with the
  correct name.
- **Linux on x86 and ARM.** There are binaries and images for 386, amd64, armv6,
  armv7 and arm64: from a Raspberry Pi Zero to a server. FreeBSD has binaries
  for amd64 and arm64.
- **Install it as you prefer:** Docker, a binary with systemd, FreeBSD rc.d, a
  Nix flake with a NixOS module, or `go install`.

These projects use go-avahi-cname in production:
[PlanktoScope](https://github.com/PlanktoScope/PlanktoScope) (scientific imaging
platform), [openUC2](https://github.com/openUC2/rpi-imswitch-os) (open-source
microscopy), and many small personal projects.

## Which devices find the names

| Device  | Result                                                                   |
| ------- | ------------------------------------------------------------------------ |
| macOS   | Finds all names. No setup.                                               |
| Linux   | Finds `photos.local` with no setup. For `git.myhost.local`, change two client files: [Linux clients](#linux-clients-names-with-three-parts). |
| Windows | Does not find the names: [Windows clients](#windows-clients).            |
| Phones  | Not tested yet. Please tell us in an issue.                              |

## Quick start

1. Make sure that Avahi runs on the Linux machine:

   ```bash
   systemctl is-active avahi-daemon
   ```

   Raspberry Pi OS and the desktop versions of Ubuntu and Debian include Avahi.
   If you see `inactive` or an error, install and start the `avahi-daemon`
   package.

2. Start the tool with Docker:

   ```bash
   docker run -d --name go-avahi-cname --restart unless-stopped --network host \
     --security-opt apparmor=unconfined \
     -v /var/run/dbus/system_bus_socket:/var/run/dbus/system_bus_socket \
     ghcr.io/grishy/go-avahi-cname:latest
   ```

   `docker logs go-avahi-cname` shows a line such as
   `INF publishing CNAMEs for subdomains domain=myhost.local.`

3. Find the host name of the machine with the `hostname` command. In the
   examples, it is `myhost`. On a Mac in the same network, try any name:

   ```bash
   ping hello.myhost.local
   ```

### Next step: one name for each service

All names go to the same machine, so they open the same page until you add a
reverse proxy. For example, this
[Caddy](https://caddyserver.com/docs/caddyfile) configuration sends each name to
a different service:

```caddy
http://git.myhost.local {
	reverse_proxy localhost:3000
}

http://photos.myhost.local {
	reverse_proxy localhost:2342
}
```

## Two modes

|                                            | `subdomain` (default)        | `cname`                       |
| ------------------------------------------ | ---------------------------- | ----------------------------- |
| Names                                      | all names `*.myhost.local`   | only the names that you give  |
| Names outside your host, as `photos.local` | no                           | yes                           |
| Configuration                              | none                         | a list of names               |

Most people need `subdomain`. It is the default command of the Docker image.

The tool gives the names to the Avahi daemon over D-Bus. Avahi sends the
answers on the network.

### `subdomain`: answer for all subdomains

![Architecture of the subdomain mode](./docs/arch_subdomain.excalidraw.svg)

```bash
go-avahi-cname subdomain
```

1. A device asks the network: "Which address has `git.myhost.local`?"
2. Avahi and go-avahi-cname both receive the question on UDP port 5353.
3. The name ends with `myhost.local`, so go-avahi-cname gives Avahi the alias
   `git.myhost.local` → `myhost.local`.
4. Avahi now answers the questions for this name.

The first question for a new name can stay without an answer, because the
alias is not ready yet. Devices ask again after a short time, and then they
get the answer.

The tool keeps the 256 names that devices asked for most recently. When a new
name comes, it replaces the oldest one. If a device asks for the old name
again, the tool adds it again.

### `cname`: publish the names that you give

![Architecture of the cname mode](./docs/arch_cname.excalidraw.svg)

```bash
go-avahi-cname cname git photos.local.
```

- `git` becomes `git.myhost.local`. The tool adds your host name to each name
  that does not end with a dot.
- `photos.local.` ends with a dot, so the tool uses it as it is. Without the
  dot, it becomes `photos.local.myhost.local`.

The names stay until the tool stops. Every 5 minutes (`--interval`), the tool
checks that Avahi still has them. If not, the tool stops.

## Options

| Option          | Environment | Default              | Command   | Meaning                                                   |
| --------------- | ----------- | -------------------- | --------- | --------------------------------------------------------- |
| `--ttl`         | `TTL`       | `600`                | both      | Seconds that clients can keep a record in their cache     |
| `--fqdn`        | `FQDN`      | host name from Avahi | both      | Domain for the names, for example `lab.local`. The names still point to the host |
| `--interval`    | `INTERVAL`  | `300`                | `cname`   | Seconds between checks of the records in Avahi            |
| `--debug`, `-d` | `DEBUG`     | `false`              | both      | Show each step in the log                                 |

The environment variables are useful in Docker. Run
`go-avahi-cname <command> --help` for all details.

## Installation

The tool exits when it cannot continue correctly, for example when Avahi
restarts. Thus, always run it with a supervisor that starts it again: the
Docker restart policy, systemd or NixOS. All examples below do this.

### Docker

The images are in
[Packages](https://github.com/grishy/go-avahi-cname/pkgs/container/go-avahi-cname).
Use a version tag instead of `latest` if you want to control updates.

The `docker run` command in [Quick start](#quick-start) has these options:

- `--network host`: the tool must see the mDNS traffic of the host.
- `-v /var/run/dbus/system_bus_socket:...`: the tool talks to the Avahi of the
  host through this D-Bus socket.
- `--security-opt apparmor=unconfined`: on Ubuntu, the default AppArmor profile
  of Docker blocks D-Bus
  ([#28](https://github.com/grishy/go-avahi-cname/issues/28)). On Debian and on
  hosts without AppArmor, this option has no effect, and you can remove it.
- `--restart unless-stopped`: Docker starts the tool again after it exits.

To use the `cname` mode, add the command and the names after the image name:
`ghcr.io/grishy/go-avahi-cname:latest cname git photos`.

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

### Binary with systemd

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
Requires=avahi-daemon.service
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

`Requires=` restarts the tool when Avahi restarts. Do not use `DynamicUser=yes`:
the D-Bus daemon of Debian and Ubuntu rejects such users.

### FreeBSD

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

`daemon -r` starts the tool again after it exits. The tool runs as the user
`avahi`, because FreeBSD lets only the same user or root share port 5353 with
Avahi. The log is in `/var/log/messages`. For the `cname` mode, set the
command and the names, and restart the service:

```sh
sysrc go_avahi_cname_args="cname git photos"
service go_avahi_cname restart
```

### Nix and NixOS

Try it without installation:

```bash
nix run github:grishy/go-avahi-cname -- --help
```

On NixOS, add the flake to your system flake and enable the service:

```nix
{
  inputs.go-avahi-cname.url = "github:grishy/go-avahi-cname";

  outputs = { nixpkgs, go-avahi-cname, ... }: {
    nixosConfigurations.myhost = nixpkgs.lib.nixosSystem {
      modules = [
        ./configuration.nix
        go-avahi-cname.nixosModules.default
        {
          services.go-avahi-cname.enable = true;
          # For the cname mode:
          # services.go-avahi-cname.args = [ "cname" "git" "photos" ];
        }
      ];
    };
  };
}
```

The module also enables Avahi and lets it publish the records of the tool.
NixOS does not allow this by default. The flake also has the package
(`packages.<system>.default`) and an overlay (`overlays.default`). nixpkgs has
the package `go-avahi-cname` too, but its version can be older.

### Go

```bash
go install github.com/grishy/go-avahi-cname/v3@latest
```

## Troubleshooting

Run the tool with `--debug` to see each step:

```bash
go-avahi-cname --debug subdomain
```

### Avahi settings on the server

These settings are in `/etc/avahi/avahi-daemon.conf`:

- **`disallow-other-stacks=yes`** blocks the `subdomain` mode
  ([#41](https://github.com/grishy/go-avahi-cname/issues/41)). The tool cannot
  listen on port 5353 and stops with an error. Set it to `no` (the default).
- **`disable-user-service-publishing=yes`** makes Avahi refuse the records
  with the error "Not permitted". Set it to `no` (the default).

### Linux clients: names with three parts

The default nss-mdns settings on Linux do not find names with more than two
parts, such as `git.myhost.local`
([#24](https://github.com/grishy/go-avahi-cname/issues/24)). The module
`mdns4_minimal` rejects them
([nss-mdns](https://github.com/avahi/nss-mdns#etcmdnsallow)).

On the client, do these two steps:

1. In `/etc/nsswitch.conf`, change the `hosts:` line to:

   ```
   hosts: files mdns [NOTFOUND=return] dns
   ```

2. Create `/etc/mdns.allow` with these two lines:

   ```
   .local.
   .local
   ```

### Windows clients

Windows 11 does not find the names
([#30](https://github.com/grishy/go-avahi-cname/issues/30)). Its mDNS client
does not use an alias (CNAME record) in the answer, and it does not ask for
names with more than two parts. On Windows, use the host name, or add the names
to the DNS server of your network.

### IPv6

The `subdomain` mode receives only IPv4 mDNS questions. If a client asks only
over IPv6, the tool does not see the question. Users report that this setting
in `/etc/avahi/avahi-daemon.conf` on the server helps
([#18](https://github.com/grishy/go-avahi-cname/issues/18)): `use-ipv6=no`.

## Upgrade from v2

- The Go module path is now `github.com/grishy/go-avahi-cname/v3`. `go install`
  with `@latest` now installs the latest version.
- The tool stops on errors that it cannot repair, and when Avahi restarts or
  changes the host name. Before, it tried again or continued with old data.
  Use a restart policy (see [Installation](#installation)).
- Logs and errors go to stderr, not stdout.
- `--version` prints one line.
- The container runs as the user `nobody` (65534), not as root.
- `--ttl 0` and `--interval 0` are errors.
- Release binaries are for Linux and FreeBSD. There are no macOS binaries: they
  did not work, because macOS has no Avahi.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for the checks and the release steps.

## Source of inspiration

- [PythonPublishAlias](https://web.archive.org/web/20151016190620/http://www.avahi.org/wiki/Examples/PythonPublishAlias)
- [mdns-publisher](https://pypi.org/project/mdns-publisher/)
- [nfam/mdns-subdomain](https://github.com/nfam/mdns-subdomain)
