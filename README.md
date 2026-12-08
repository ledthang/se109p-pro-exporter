# SE109P Pro exporter

Documentation-first project for collecting telemetry from the Mercury SE109P Pro managed switch over its native HTTP management interface.

**Status:** discovery only. No exporter implementation, deployment, or releases yet.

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

A lightweight standalone read-only collector, with Go, native deployment, JSON and Prometheus output as proposed implementation choices. No database is required for the initial exporter. These are design proposals, not implemented features.

## Security

Use only on switches you administer. Management HTTP is unencrypted and the firmware password transformation is not cryptographic protection. Restrict management access, keep credentials outside source control, and never publish session cookies, tokens, real device identifiers, or unsanitized HTTP captures. Do not invoke configuration or reset endpoints.

The documentation is based on direct observations of the above firmware on 2026-12-08. Other models and firmware versions remain untested.
