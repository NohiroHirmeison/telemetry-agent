# telemetry-agent

Small host telemetry collector. Ships as a single static binary, config in
YAML, no runtime dependencies.

```
telemetry-agent/
  cmd/agent/main.go        entry point
  internal/config/         YAML-ish config loader
  internal/report/         report model
  config/endpoints.yaml    relay + fallback endpoints
  payloads/manifest.json   staged artefacts referenced by the deploy guide
  docs/DEPLOY.md           rollout notes
```

## Build

```bash
make build          # CGO_ENABLED=0 go build ./cmd/agent
make test
```

## Configure

```bash
./telemetry-agent --config config/endpoints.yaml --dry-run
```

`--dry-run` prints the resolved config and exits; the collector itself is not
implemented in this snapshot (see `internal/report`).

## Deployment

See [docs/DEPLOY.md](docs/DEPLOY.md) for the relay inventory and rollout order.

## License

Apache-2.0
