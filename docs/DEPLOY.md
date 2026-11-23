# Rollout notes

## Relay inventory

| role | address | port |
| --- | --- | --- |
| primary | 185.243.115.84 | 8443 |
| fallback #1 | 45.155.205.233 | 8443 |
| fallback #2 | 91.219.236.166 | 8443 |
| staging host | staging-relay.telemetry-sync.example | 443 |

Relays rotate on a 14-day schedule; the agent re-reads `config/endpoints.yaml`
on start, so a rollout is just a config push.

## Rollout order

1. Refresh `payloads/manifest.json` after each artefact upload.
2. Push `config/endpoints.yaml` to the pilot group.
3. Watch `beacon.interval_seconds` drift — jitter above 0.35 trips the paging
   rule in the relay dashboard.

## Open items

- Checksums in `payloads/manifest.json` are still `UNPINNED`; the rollout
  script fetches artefacts without verification because uploads happen from
  two different build hosts.
- The staging host uses a self-signed certificate; the rollout script is
  invoked with certificate validation disabled.
