# Implementation constraints and validation backlog

This is a discovery handoff, not a claim that the exporter exists.

## Proposed MVP

A standalone native Go executable, no headless browser, no Docker requirement, no persistent database. Configure target URL, username and secret source at runtime. Expose normalized snapshots as JSON and Prometheus metrics. Start with one switch per process, configurable listen address, request timeout and polling cadence. Keep endpoint-specific parsers independent from transport and metric rendering.

Suggested starting cadence (not benchmarked): dashboard and basic counters every 30–60 seconds; PoE every 60 seconds; detailed counters and configuration snapshots less frequently (e.g. 5 minutes). All intervals configurable. Serialize requests and reuse the authenticated client. Avoid a fresh switch login for every external metrics scrape; serve cached snapshots with explicit freshness and scrape health. Do not mark an unreachable device's ports as down or overwrite last valid telemetry with zeroes.

## Validation backlog

- [x] Native HTTP login and authenticated page retrieval.
- [x] Root g_tid discovery and detailed statistics fetch for all nine ports.
- [x] Main dashboard speed, throughput and PoE scaling.
- [x] Basic and detailed packet index mapping from firmware rendering.
- [x] VLAN bitmask and PVID field discovery.
- [x] PoE voltage, current, status, PD class and priority mapping.
- [x] Menu inventory and configuration page schema discovery.
- [ ] Test session idle timeout, active-session lifetime, renewal, failed login/backoff and concurrent browser/exporter behavior. Investigate the observed no-cookie authenticated-looking response; do not assume source-IP authentication.
- [ ] Determine counter width, reboot/reset behavior and whether basic/detailed counters share an epoch. Do not intentionally clear production counters for testing. Use synthetic wrap fixtures first.
- [ ] Verify throughput sampling window and refresh semantics, including behavior on link loss.
- [ ] Validate MAC lookup with a known local device, optional VLAN behavior, result port numbering, response schema on misses and session requirements. Keep disabled by default until validated.
- [ ] Validate speed/duplex edge cases, flow-control and any unknown enums; test an SFP+ link when available.
- [ ] Test whether read-only credentials exist and work; use least privilege if supported.
- [ ] Test load and memory consumption on the intended low-resource Linux host.
- [ ] Verify compatibility with any additional firmware or hardware revisions before claiming support.

## Parser and transport tests

Create small synthetic or manually sanitized fixtures of the embedded object declarations. Raw captured files remain on the discovery host and have not been uploaded; do not publish them wholesale. Strip passwords, transformed passwords, cookies, g_tid, MAC/IP addresses, DNS names, device labels and actual topology. Prefer representative synthetic values over replaying real device identities or network configuration. No full vendor JS assets are needed in the repository.

Cover:
- Success and login-page responses, HTTP 200 login rejection, network timeout, truncated body and unknown firmware.
- JavaScript literals with unquoted keys, trailing commas, single quotes, hex masks, padded arrays and unexpected fields.
- Nine physical ports despite 11-entry arrays; eight PoE ports; zero-based detailed query indexing.
- Unsigned counters larger than 2^31-1, possible wraps and discontinuities. Reject negative counter deltas until classified.
- Unknown status/PD-class codes, absent measurements versus true zero, disabled/down link semantics.
- VLAN masks with overlapping untagged membership and distinct PVIDs.
- Partial collection failure and stale snapshots, without falsely reporting a healthy fresh scrape.
- Mock HTTP login and token flow with fake credentials and cookies; assert that only allowlisted endpoints are requested.

## Proposed metric design

Use a consistent se109p_ prefix. Example names (not an implemented contract): se109p_up, se109p_scrape_success, se109p_last_success_timestamp_seconds, se109p_uptime_seconds, se109p_port_admin_up, se109p_port_link_up, se109p_port_speed_bits_per_second, se109p_port_receive_bits_per_second, se109p_port_transmit_bits_per_second, se109p_port_rx_good_packets_total, se109p_port_tx_failed_packets_total, se109p_poe_budget_watts, se109p_poe_consumption_watts, se109p_port_poe_power_watts, se109p_port_poe_voltage_volts, se109p_port_poe_current_amperes (raw mA / 1000), se109p_port_poe_status_code.

Use gauges for instantaneous rates and status. For cumulative device counters, validate discontinuity behavior before promising monotonic totals; keep raw observations separate if needed. Use low-cardinality device and physical-port labels; do not put MAC lookup results in regular metric labels. JSON can retain configuration and raw enum values alongside normalized metrics. No exact bytes-total metric until a true octet counter is confirmed.

## Security and operating limits

Management traffic is HTTP and the encoded password is replayable. Restrict management network access, keep secrets in protected runtime files/environment, and do not log URLs containing tokens. Rotate credentials if exposed in earlier diagnostic captures. Disable redirects to other origins and never send credentials to a different host. Use bounded body sizes and timeouts. Do not execute downloaded JavaScript. No configuration mutation, PoE reset, port reset, cable test or counter-clear endpoints.

No service has been installed by this documentation work. Existing switch configuration and monitoring infrastructure are unchanged.
