# SE109P Pro exporter

Documentation-first project for collecting telemetry from the Mercury SE109P Pro managed switch over its native HTTP management interface.

**Status:** initial MVP implementation; live-device validation and release pending.

## Verified device

- Mercury SE109P Pro, hardware 1.0
- Firmware: 1.0.0 Build 20240611 Rel.38958
- Nine physical ports (eight PoE RJ45 and one SFP+).
- HTTP management pages return embedded JavaScript data objects; no browser runtime is required for collection.
- UDP/161 returned port-unreachable on the tested device. This establishes that SNMP was not listening, not that every firmware lacks SNMP.

## Documentation

- [HTTP protocol and endpoint inventory](docs/protocol.md)
- [Telemetry field mappings](docs/telemetry.md)
- [Implementation constraints and validation backlog](docs/validation.md)

## Intended scope

A standalone read-only Go collector with cached JSON and Prometheus output. No external dependencies or database. The initial implementation polls a full snapshot, including all nine detail pages, on a single configurable interval. MAC lookup and additional configuration pages are deferred.

## Security

Use only on switches you administer. Management HTTP is unencrypted and the firmware password transformation is not cryptographic protection. Restrict management access, keep credentials outside source control, and never publish session cookies, tokens, real device identifiers, or unsanitized HTTP captures. Do not invoke configuration or reset endpoints.

The documentation is based on direct observations of the above firmware on 2026-12-08. Other models and firmware versions remain untested.

## Build and run

Requires Go 1.22 or newer.

```sh
go test ./...
go build -o se109p-pro-exporter .
./se109p-pro-exporter -target http://192.0.2.10 -username monitor -password-file /path/to/protected/password -interval 60s
```

Use the real switch address instead of the documentation address. Password may alternatively be supplied via SE109P_PASSWORD. Default listen address is 127.0.0.1:9876; expose remotely only through a trusted restricted network. API endpoints: /metrics, /api/v1/snapshot, /healthz. JSON retains the last successful snapshot on failure with HTTP 503 and Healthy=false. Metrics omit stale device values and expose se109p_up=0. Packet observations use _raw suffix pending counter-width validation. All requests use a single session and collection loop. Do not use this initial version as a production alerting source until live validation is complete.
