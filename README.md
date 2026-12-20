# lasergraph-dsp-mock

[![CI](https://github.com/laser-zentrale-de/lasergraph-dsp-mock/actions/workflows/ci.yaml/badge.svg)](https://github.com/laser-zentrale-de/lasergraph-dsp-mock/actions/workflows/ci.yaml)
[![Release](https://github.com/laser-zentrale-de/lasergraph-dsp-mock/actions/workflows/release.yaml/badge.svg)](https://github.com/laser-zentrale-de/lasergraph-dsp-mock/actions/workflows/release.yaml)
[![Latest release](https://img.shields.io/github/v/release/laser-zentrale-de/lasergraph-dsp-mock)](https://github.com/laser-zentrale-de/lasergraph-dsp-mock/releases/latest)
[![Container image](https://ghcr-badge.egpl.dev/laser-zentrale-de/lasergraph-dsp-mock/latest_tag?trim=major&label=image)](https://github.com/laser-zentrale-de/lasergraph-dsp-mock/pkgs/container/lasergraph-dsp-mock)

Simulates Lasergraph DSPs for testing the application without hardware. Every
mock logs its traffic to the console as `HH:MM:SS.mmm [tag] message`.

## Features

### TCP mock

Listens on `TCP_COUNT` consecutive TCP ports starting at `TCP_PORT`
(default `8210`, `8211`, `8212`) and logs every connection and every received
command line. It never answers, like a real DSP.

See [Configuration](#configuration).

In the application, add one DSP per port, e.g. IP `127.0.0.1`, ports `8210`,
`8211`, `8212`. Stop the mock (or leave a port out of the range) to test an
unreachable DSP.

## Configuration

All variables are optional; the defaults work out of the box.

| Variable    | Default   | Description                                 |
|-------------|-----------|---------------------------------------------|
| `TCP_HOST`  | `0.0.0.0` | Address the TCP mock binds to               |
| `TCP_PORT`  | `8210`    | First TCP port                              |
| `TCP_COUNT` | `3`       | Number of consecutive TCP ports (one per DSP)|

Publish the port range `TCP_PORT` … `TCP_PORT + TCP_COUNT - 1`.

## Run the prebuilt image

Releases are automated with [release-please](https://github.com/googleapis/release-please):
it keeps a release PR with the `CHANGELOG.md` up to date based on the
Conventional Commits on `main`. Merging that PR creates the tag and GitHub
release and publishes the image to the GitHub Container Registry:

```sh
docker run --rm -e TCP_PORT=8210 -e TCP_COUNT=3 -p 8210-8212:8210-8212 \
  ghcr.io/laser-zentrale-de/lasergraph-dsp-mock:latest
```

## Run with Docker

```sh
docker compose up --build
```

For more DSPs, change `TCP_COUNT` and the port range in `compose.yaml`
(e.g. `5` and `8210-8214:8210-8214`).

## Run without Docker

Requires Go 1.27 or newer; no external dependencies.

```sh
go run .
```

Run tests with `go test ./...`.
