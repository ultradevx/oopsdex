# The image ghcr.io/ultradevx/oopsdex: the program of a release, and nothing else that can run.
# release.yml builds it after scripts/build-release.sh. docs/docker.md says how to use it.
FROM --platform=$BUILDPLATFORM alpine:3 AS certificates
# Without them, Oopsdex can't check who it talks to, for example in "oopsdex update".
RUN apk add --no-cache ca-certificates

FROM scratch
ARG TARGETARCH
COPY --from=certificates /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# "oopsdex update" knows by this place that it is the image, see internal/update.
COPY --chmod=755 dist/oopsdex_linux_${TARGETARCH} /oopsdex
# Not root. Nobody has this number on a usual computer.
USER 65532:65532
WORKDIR /src
ENTRYPOINT ["/oopsdex"]
