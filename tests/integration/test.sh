#!/bin/sh
# Run the Avahi integration tests in an isolated Docker container.
# Usage: tests/integration/test.sh [results-dir]
# The script copies the logs and the mDNS capture to results-dir.
set -eu

results=${1:-$(mktemp -d)}
mkdir -p "$results"
results=$(cd "$results" && pwd)
cd "$(dirname "$0")/../.."

name=go-avahi-cname-integration
bin=$(mktemp -d)
cleanup() {
    docker rm -f "$name" > /dev/null 2>&1 || true
    docker network rm "$name" > /dev/null 2>&1 || true
    rm -rf "$bin"
}
trap cleanup EXIT

# Build for the Docker engine, not for the host.
arch=$(docker version --format '{{.Server.Arch}}')
export CGO_ENABLED=0 GOOS=linux GOARCH="$arch"
go test -tags=integration -c -o "$bin/publisher.test" ./internal/avahi
go build -o "$bin/go-avahi-cname" .

docker build -t "$name:local" tests/integration
# Multicast needs a bridge network. Docker --internal omits the route for it.
docker network create "$name" > /dev/null
status=0
docker run --name "$name" --network "$name" --hostname cname-test \
    -e AVAHI_TEST_BINARY=/go-avahi-cname \
    -v "$bin/publisher.test:/publisher.test:ro" \
    -v "$bin/go-avahi-cname:/go-avahi-cname:ro" \
    "$name:local" || status=$?

docker cp "$name:/results/." "$results/" || true
docker logs "$name" > "$results/container.log" 2>&1 || true
echo "Results: $results"
exit "$status"
