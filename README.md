# SE109P Pro Exporter

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[![CI](https://github.com/ledthang/se109p-pro-exporter/actions/workflows/ci.yml/badge.svg)](https://github.com/ledthang/se109p-pro-exporter/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ledthang/se109p-pro-exporter)](https://github.com/ledthang/se109p-pro-exporter/releases)
![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8)

A lightweight, read-only Prometheus exporter and JSON API for the **Mercury SE109P Pro** managed switch. It collects telemetry directly from the switch's native HTTP management interface, without SNMP, a browser, Docker, or a database.

## Quick start

You need a Linux amd64 or arm64 host and a switch account that can sign in to the management interface. Check [compatibility](#compatibility) and keep this traffic on a trusted management network.

Download the architecture-specific binary and `SHA256SUMS` from the same [release](https://github.com/ledthang/se109p-pro-exporter/releases) into a fresh directory. Set `binary` to the downloaded filename (`se109p-pro-exporter-linux-arm64` on arm64). Replace the documentation address and sample username with your own. In Bash, verify the binary before running it:

```bash
(
  set -euo pipefail
  binary=se109p-pro-exporter-linux-amd64
  checksum=$(awk -v file="$binary" '$2 == file { print; n++ } END { if (n != 1) exit 1 }' SHA256SUMS)
  printf '%s\n' "$checksum" | sha256sum --check --strict
  chmod +x "$binary"
  read -rsp "Switch password: " SE109P_PASSWORD
  printf '\n'
  export SE109P_PASSWORD
  exec "./$binary" -target http://192.0.2.10 -username monitor
)
```

The password stays in the foreground process environment instead of appearing in shell history or process arguments. The default HTTP listen address is 127.0.0.1:9876. In a second shell, after initial collection finishes:

```bash
curl -f http://127.0.0.1:9876/healthz
curl -s http://127.0.0.1:9876/metrics
curl -s http://127.0.0.1:9876/api/v1/snapshot
```

## Features

- Link state, negotiated speed, RX/TX throughput and per-port packet statistics.
- PoE budget, power, voltage, current, PD class, priority and fault status.
- VLAN membership, PVID, LAG, loop protection, isolation, mirroring and system identity.
- Independent polling intervals, one reusable authenticated HTTP session and login failure backoff.
- Cached JSON snapshots and Prometheus metrics with per-group health, collection duration and freshness.
- Native Linux amd64/arm64 binaries, SHA256 checksums and hardened systemd deployment.

The exporter never submits switch configuration changes, clears counters or resets ports.

## Compatibility

| Device | Hardware | Firmware | Status |
| --- | --- | --- | --- |
| Mercury SE109P Pro | 1.0 | 1.0.0 Build 20240611 Rel.38958 | Live tested |

The tested switch has eight PoE RJ45 ports and one SFP+ port. UDP/161 was closed on this unit; other firmware versions and models are not yet validated.

## Install as a systemd service

On a Linux host with systemd, download the architecture-specific binary, `deploy.tar.gz`, and `SHA256SUMS` from the **same release** into a fresh directory. Set `binary` to the downloaded filename. Check that **both** files report `OK` before extracting and installing:

```bash
binary=se109p-pro-exporter-linux-amd64
verify_release() {
  for artifact in "$binary" deploy.tar.gz; do
    checksum=$(awk -v file="$artifact" '$2 == file { print; n++ } END { if (n != 1) exit 1 }' SHA256SUMS) || return 1
    printf '%s\n' "$checksum" | sha256sum --check --strict || return 1
  done
}
verify_release && tar -xzf deploy.tar.gz && sudo bash deploy/install.sh "./$binary"
```

Stop any foreground exporter before starting the service. Edit the configuration:

```bash
sudoedit /etc/se109p-pro-exporter/config.json
```

Set Target and Username. Store the password separately with restricted permissions:

```bash
sudo bash -c 'umask 077; read -rsp "Switch password: " p; echo; printf "%s" "$p" > /etc/se109p-pro-exporter/password'
sudo chown root:se109p-exporter /etc/se109p-pro-exporter/password
sudo chmod 0640 /etc/se109p-pro-exporter/password
sudo systemctl enable --now se109p-pro-exporter
```

Check the service with:

```bash
systemctl status se109p-pro-exporter --no-pager
journalctl -u se109p-pro-exporter -n 30 --no-pager
curl -f http://127.0.0.1:9876/healthz
```

Initial collection takes several seconds. The service uses a dedicated non-root account and starts on boot.

**Upgrade:** verify new release assets, rerun the installer, then restart the service. Existing configuration and password are preserved.

**Uninstall:** run sudo bash deploy/uninstall.sh. Configuration, credentials and the service account are intentionally retained.

## Configuration

Example configuration ([download template](deploy/config.example.json)):

```json
{
  "Target": "http://192.0.2.10",
  "Username": "monitor",
  "Listen": "127.0.0.1:9876",
  "PasswordFile": "/etc/se109p-pro-exporter/password",
  "Timeout": "5s",
  "PortsInterval": "15s",
  "PoEInterval": "30s",
  "DetailsInterval": "60s",
  "ConfigInterval": "300s"
}
```

| Group | Default interval | Data |
| --- | --- | --- |
| ports | 15s | Link, speed, throughput, basic counters, uptime, loop status |
| poe | 30s | Power budget and per-port PoE telemetry |
| details | 60s | Detailed RX/TX packet counters |
| config | 300s | Identity, VLAN, PVID, LAG, isolation, mirroring, port settings |

Use -config to load JSON. Explicit CLI flags override the corresponding file settings; the legacy -interval overrides all group intervals. Minimum polling interval is 10s. Requests are serialized; slow groups can delay other groups. Use -h for available flags and -version for build identity.

## API and monitoring

| Endpoint | Purpose |
| --- | --- |
| GET /metrics | Prometheus text exposition |
| GET /api/v1/snapshot | Cached JSON telemetry and per-group health |
| GET /healthz | HTTP 200 when all groups are healthy, 503 otherwise |

Example Prometheus configuration for a local scraper:

```yaml
scrape_configs:
  - job_name: se109p
    scrape_interval: 15s
    static_configs:
      - targets: ['127.0.0.1:9876']
```

Selected metrics:

| Metric | Unit / meaning |
| --- | --- |
| se109p_up | All groups healthy (1/0) |
| se109p_uptime_seconds | Switch uptime |
| se109p_port_link_up | Per-port link state |
| se109p_port_speed_bits_per_second | Negotiated speed |
| se109p_port_receive_bits_per_second | RX throughput |
| se109p_port_transmit_bits_per_second | TX throughput |
| se109p_port_rx_crc_packets_raw | Raw CRC observations |
| se109p_poe_budget_watts | Global PoE limit |
| se109p_port_poe_power_watts | Per-port power draw |
| se109p_port_poe_status_code | Raw PoE status enum |
| se109p_group_up | Per-group health |
| se109p_group_duration_seconds | Last collection duration |
| se109p_group_last_success_timestamp_seconds | Per-group freshness |
| se109p_group_errors_total | Collection failures |
| se109p_login_attempts_total | Authentication attempts |
| se109p_login_failures_total | Authentication failures |
| se109p_session_expiries_total | Detected session expiries |

A failed group is omitted from current metrics while healthy groups remain available. JSON retains last successful data and returns HTTP 503 on partial failure. Check Groups and LastSuccess before using cached values. The legacy last-success timestamp refers to the ports group. Raw packet counters are not guaranteed monotonic; do not treat them as validated 64-bit counters.

## Validation and limitations

The original MVP was tested on a low-resource Linux amd64 host for nine minutes, with nine healthy observations, approximately 12.7 MiB RSS and 0.3% average CPU. The expanded systemd build was subsequently tested successfully: all four groups healthy, zero collection errors and one login across repeated initial polling cycles. These are short live tests, not long-term performance guarantees.

- MAC lookup protocol identified but not implemented; full FDB enumeration is unverified.
- Counter width, rollover and long-term session expiry/recovery remain unverified.
- No confirmed cumulative byte counters, CPU, RAM or temperature metrics from the switch.
- Linux arm64 is cross-compiled; live hardware testing was performed on amd64.
- Other firmware versions may use different management schemas.

## Security

Use only on switches you administer. The switch's HTTP interface is unencrypted and its password transformation is replayable. Keep management traffic on a restricted network. The exporter API has no authentication; bind to loopback unless access is protected separately. Never expose credentials, tokens, raw management captures or private topology in public issues.

## Development

Requires Go 1.22 or newer. No third-party Go dependencies.

```bash
go vet ./...
go test -race ./...
go build -o se109p-pro-exporter .
```

CI builds Linux amd64 and arm64 binaries with embedded version information and publishes deployment assets and checksums. Main-branch builds are prereleases; version tags produce versioned releases.

Protocol research: [HTTP endpoints](docs/protocol.md) · [Telemetry mappings](docs/telemetry.md) · [Validation backlog](docs/validation.md).

This is an independent project, not affiliated with Mercury.

## License

[MIT](LICENSE).
