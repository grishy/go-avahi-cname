# syntax=docker/dockerfile:1

# GoReleaser builds the binary and puts it in the build context at
# $TARGETPLATFORM/go-avahi-cname. See dockers_v2 in .goreleaser.yaml.
FROM scratch
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/go-avahi-cname /go-avahi-cname
# Run as nobody: port 5353 and the D-Bus socket do not need root.
USER 65534:65534

EXPOSE 5353/udp

ENTRYPOINT ["/go-avahi-cname"]
CMD ["subdomain"]
