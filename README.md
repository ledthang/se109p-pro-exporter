# SE109P Pro exporter

Documentation-first project for collecting telemetry from the Mercury SE109P Pro managed switch over its native HTTP management interface.

**Status:** MVP live-validated on the target firmware; expanded collectors and systemd deployment require live verification.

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

A standalone read-only Go collector with cached JSON and Prometheus output. No external dependencies or database. Independent serialized polling groups share one session. Defaults: ports/basic counters 15s, PoE 30s, detailed counters 60s, configuration 300s. MAC lookup remains deferred pending live protocol validation.

## Security

Use only on switches you administer. Management HTTP is unencrypted and the firmware password transformation is not cryptographic protection. Restrict management access, keep credentials outside source control, and never publish session cookies, tokens, real device identifiers, or unsanitized HTTP captures. Do not invoke configuration or reset endpoints.

The documentation is based on direct observations of the above firmware on 2026-12-08. Other models and firmware versions remain untested.

## Build and run

Prebuilt Linux amd64 and arm64 binaries are available from [Releases](https://github.com/ledthang/se109p-pro-exporter/releases). Building from source requires Go 1.22 or newer.

```sh
go test ./...
go build -o se109p-pro-exporter .
./se109p-pro-exporter -target http://192.0.2.10 -username monitor -password-file /path/to/protected/password -interval 60s
```

Use the real switch address instead of the documentation address. Password may alternatively be supplied via SE109P_PASSWORD. Default listen address is 127.0.0.1:9876; expose remotely only through a trusted restricted network. API endpoints: /metrics, /api/v1/snapshot, /healthz. JSON retains each group's last successful data with group health and timestamps. HTTP 503 and Healthy=false indicate at least one unhealthy group. Metrics omit failed groups, retain successful groups, and expose se109p_up=0 on partial failure. The legacy last-success timestamp now refers to the ports group. Packet observations use _raw suffix pending counter-width validation. All requests use a single session and collection loop. Raw configuration and telemetry fields remain available for backward compatibility. Use group health and freshness for alerts; do not infer exact byte counters or counter rollover.

## Native systemd deployment

Download the architecture-specific binary, deploy.tar.gz and SHA256SUMS from the same release into a new directory. Verify both downloaded assets before extracting or installing:

```sh
sha256sum --ignore-missing -c SHA256SUMS
tar -xzf deploy.tar.gz
sudo bash deploy/install.sh ./se109p-pro-exporter-linux-amd64
sudoedit /etc/se109p-pro-exporter/config.json
```

Set Target and Username in config.json, leave PasswordFile pointing to the protected file, and enter the switch password without putting it in shell history:

```sh
sudo bash -c 'umask 077; read -rsp "Switch password: " p; echo; printf "%s" "$p" > /etc/se109p-pro-exporter/password'
sudo chown root:se109p-exporter /etc/se109p-pro-exporter/password
sudo chmod 0640 /etc/se109p-pro-exporter/password
sudo systemctl enable --now se109p-pro-exporter
curl -f http://127.0.0.1:9876/healthz
```

Stop any foreground exporter first. For upgrades, verify new assets, rerun install.sh and restart the service; existing config is preserved. To uninstall run deploy/uninstall.sh; credentials, config and account are retained intentionally. The installer does not start the service or modify the switch. Check journalctl -u se109p-pro-exporter for collection errors.

## Configuration and diagnostics

Use -config with the sample JSON in deploy/config.example.json. Explicit CLI options override corresponding JSON settings; the legacy -interval overrides all group intervals. Use -version to identify the release. Per-group diagnostics include group_up, group_duration_seconds, group_attempts_total, group_errors_total, group_last_success_timestamp_seconds. Login attempts/failures and detected session expiries are also exported. All metric names have the se109p_ prefix. JSON contains Groups with per-group health and LastSuccess. Configuration includes identity, port settings, LAG, isolation, mirroring and loop protection. VLAN/PVID and LAG membership codes and PoE administrative state are exported. Configuration data may contain private network identifiers; keep the API restricted.

## Validation status

The original full-snapshot MVP ran for nine minutes on a low-resource Linux amd64 host, with nine healthy observations, about 12.7 MiB RSS and 0.3% average CPU. A configured 30s interval produced approximately 34s between collections. The expanded scheduler targets start-to-start intervals with no concurrent switch requests; slow groups can delay other groups. The new build needs its own live test. Counter width and long-term session lifecycle remain unresolved. No stable v0.1.0 claim until verified.
