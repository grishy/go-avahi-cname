## Development Setup

```bash
git clone https://github.com/grishy/go-avahi-cname.git
cd go-avahi-cname
go build -o go-avahi-cname .
```

The Nix flake gives a shell with Go, golangci-lint and GoReleaser: `nix develop`.

## Before Committing

Format the code:

```bash
golangci-lint fmt ./...
```

Run the checks. The `test` job in `.github/workflows/commit.yml` runs the same
commands. All checks must pass.

```bash
go mod verify
golangci-lint run --build-tags integration ./...
go test -race -shuffle=on -count=1 ./...
```

Run the [integration tests](#isolated-integration-tests) too.

## Testing Locally

You need a Linux machine with Avahi daemon running.

```bash
# Run with debug logging
./go-avahi-cname --debug subdomain

# From another terminal or device
ping anything.yourhostname.local
```

### Isolated integration tests

These tests use real Avahi and D-Bus daemons in Docker, including multicast DNS
and shutdown checks for both CLI modes. They are excluded from `go test ./...`
by the `integration` build tag.

Start Docker. Then run:

```sh
tests/integration/test.sh [results-dir]
```

The script builds the test binaries for the Docker engine architecture. It
runs the tests in a container on a dedicated bridge network, without host
networking or the host D-Bus socket. It copies the logs and the mDNS capture
to `results-dir` (default: a new temporary directory) and prints the path. It
removes the container and the network, and exits with the test status.

## Code Style

This project uses [golangci-lint](https://golangci-lint.run/) with the config
in `.golangci.yml`. It also checks the format with `gofumpt`, `goimports` and
`golines`.

A few principles:

- Meaningful variable names — no abbreviations unless standard
- Comments explain "why," not "what"
- Keep functions focused and reasonably sized

## Submitting Changes

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/your-feature`
3. Make changes, run the checks above
4. Push to your fork and open a Pull Request

## Reporting Issues

Please include:

- OS and version
- Avahi daemon version (`avahi-daemon --version`)
- Output with `--debug` flag
- Steps to reproduce

## Release Process (Maintainers)

The git tag is the only place for the version. GoReleaser puts it into the
binaries and the image.

1. Push the commit. Make sure that all CI jobs pass for it.
2. Create and push a tag on that commit:

   ```bash
   git tag -a vX.Y.Z -m "Release vX.Y.Z"
   git push origin vX.Y.Z
   ```

3. The `release` workflow runs GoReleaser. GoReleaser builds the Linux
   binaries, creates the GitHub release, and pushes the multi-platform image to
   GHCR. It does not tag a prerelease as `latest`.

To check the archives and the images locally without a push, run:

```bash
goreleaser release --snapshot --clean
docker run --rm ghcr.io/grishy/go-avahi-cname:latest-arm64 --version
```

A snapshot makes one image for each platform, with the platform in the tag
(`latest-amd64`, `latest-arm64`, `latest-armv7`). Use the tag for your machine.
The `build` job in `.github/workflows/commit.yml` does the same check.

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
