FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY *.go ./
COPY atlas ./atlas
COPY config ./config
COPY dns ./dns
COPY exporter ./exporter
COPY http ./http
COPY ntp ./ntp
COPY ping ./ping
COPY probe ./probe
COPY sslcert ./sslcert
COPY traceroute ./traceroute

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
  GOARM=${TARGETVARIANT#v} \
  go build -trimpath \
  -ldflags="-s -w" \
  -o /out/atlas_exporter .


FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

WORKDIR /app
COPY --from=builder /out/atlas_exporter /app/atlas_exporter

EXPOSE 9400
ENTRYPOINT ["/app/atlas_exporter"]
