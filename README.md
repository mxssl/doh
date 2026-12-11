# doh

[![CI](https://github.com/mxssl/doh/actions/workflows/ci.yml/badge.svg)](https://github.com/mxssl/doh/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mxssl/doh)](https://github.com/mxssl/doh/releases/latest)

Simple DNS over HTTPS (DoH) CLI client. Queries the
[Cloudflare](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/make-api-requests/dns-json/)
or [Google](https://developers.google.com/speed/public-dns/docs/doh/json)
DoH JSON APIs and prints the answer as colored text or JSON, optionally
enriched with WHOIS organization names for A/AAAA records.

## Install

### Linux amd64

```bash
curl -fLO https://github.com/mxssl/doh/releases/latest/download/doh_linux_amd64.tar.gz
tar xzf doh_linux_amd64.tar.gz doh
sudo mv doh /usr/local/bin/doh
rm doh_linux_amd64.tar.gz
```

### Linux arm64

```bash
curl -fLO https://github.com/mxssl/doh/releases/latest/download/doh_linux_arm64.tar.gz
tar xzf doh_linux_arm64.tar.gz doh
sudo mv doh /usr/local/bin/doh
rm doh_linux_arm64.tar.gz
```

### MacOS arm64 (Apple Silicon)

```bash
curl -fLO https://github.com/mxssl/doh/releases/latest/download/doh_darwin_arm64.tar.gz
tar xzf doh_darwin_arm64.tar.gz doh
sudo mv doh /usr/local/bin/doh
rm doh_darwin_arm64.tar.gz
```

### Other platforms

Prebuilt archives for Linux, macOS and Windows (amd64 and arm64) are attached
to every [release](https://github.com/mxssl/doh/releases/latest), together
with a `checksums.txt` file for verification:

```bash
curl -fLO https://github.com/mxssl/doh/releases/latest/download/checksums.txt
sha256sum --ignore-missing -c checksums.txt
```

### Go

Requires Go 1.27.5 or newer.

```bash
go install github.com/mxssl/doh@latest
```

### Docker

Multi-arch images (`linux/amd64`, `linux/arm64`) are published to
[Docker Hub](https://hub.docker.com/r/mxssl/doh). The image is based on
[distroless](https://github.com/GoogleContainerTools/distroless) `static`,
contains only the `doh` binary and CA certificates, and runs as a non-root user.

```bash
docker container run --rm mxssl/doh:latest a google.com
```

Pin a specific version for reproducibility, e.g. `mxssl/doh:v0.0.25`.

## Usage

```bash
doh [flags] [query type] [domain name]
```

`query type` is any DNS record type name accepted by the provider
(`a`, `aaaa`, `mx`, `txt`, `ns`, `cname`, `https`, ...) and is case-insensitive.

### Commands

- `doh version` - Print the version and commit

### Flags

- `--whois` - Perform WHOIS lookup for IP addresses (A and AAAA records)
- `--json` - Output results in JSON format
- `--provider` - DNS-over-HTTPS provider: `cloudflare` (default) or `google`

### Exit status

- DNS error responses such as `NXDOMAIN` are not treated as failures: the
  response is printed and `doh` exits with `0` (the error goes to stderr in
  text mode and into the `error` field in JSON mode).
- A wrong number of arguments always prints usage and exits with `1`.
- Unknown providers and network/HTTP errors exit with `1` in text mode. With
  `--json` they are reported as `{"error": "..."}` on stdout and `doh` exits
  with `0`.

## Examples

### Basic DNS query (without WHOIS)

```bash
$ doh a google.com
name: google.com
type: 1 (A)
ttl: 291
data: 142.250.200.78
```

### Using Google DNS provider

```bash
$ doh a google.com --provider google
name: google.com.
type: 1 (A)
ttl: 300
data: 142.250.184.14
```

### DNS query with WHOIS lookup

```bash
$ doh a google.com --whois
name: google.com
type: 1 (A)
ttl: 291
data: 142.250.200.78
whois: Google LLC
```

### JSON output

```bash
$ doh --json a google.com
{
  "status": 0,
  "status_name": "NOERROR",
  "flags": {
    "tc": false,
    "rd": true,
    "ra": true,
    "ad": false,
    "cd": false
  },
  "question": [
    {
      "name": "google.com.",
      "type": 1,
      "type_name": "A"
    }
  ],
  "records": [
    {
      "name": "google.com",
      "type": 1,
      "type_name": "A",
      "ttl": 115,
      "data": "142.251.36.14"
    }
  ]
}
```

### JSON output with WHOIS

```bash
$ doh --json --whois a google.com
{
  "status": 0,
  "status_name": "NOERROR",
  "flags": {
    "tc": false,
    "rd": true,
    "ra": true,
    "ad": false,
    "cd": false
  },
  "question": [
    {
      "name": "google.com.",
      "type": 1,
      "type_name": "A"
    }
  ],
  "records": [
    {
      "name": "google.com",
      "type": 1,
      "type_name": "A",
      "ttl": 47,
      "data": "142.250.179.206",
      "whois": "Google LLC"
    }
  ]
}
```

JSON output also includes the DNS response status, flags, question, authority,
additional, and comment sections when provided by the resolver. The `records`
field remains the answer section for backward compatibility.

## Development

Requires Go 1.27.5+, [Task](https://taskfile.dev) and
[golangci-lint](https://golangci-lint.run) v2.

```bash
task test         # run tests with the race detector
task lint         # run golangci-lint and the go fix modernizers check
task build        # build ./doh
task docker-build # build the Docker image locally
task update-deps  # update Go dependencies
```

Releases are created by pushing a `v*` tag; GitHub Actions then publishes the
binaries via [GoReleaser](https://goreleaser.com) and the Docker image.

## License

[The Unlicense](LICENSE)
