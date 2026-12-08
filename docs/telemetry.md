# Telemetry mapping

Verified against the SE109P Pro firmware 1.0.0 Build 20240611 Rel.38958. Field names and conversions below come from captured data and UI rendering code. Sample values are illustrative or sanitized. No live device addresses or credentials are included.

## Main dashboard: MainRpm.htm

### System identity

info_ds contains descriStr, macStr, firmwareStr, hardwareStr, ipStr, netmaskStr, gatewayStr, dnsStr and workTime (single-element string arrays), dhcpEnable and dnsEnable. workTime uses a string such as "79 day - 19 hour - 44 min - 25 sec"; parse to seconds. SystemInfoRpm.htm additionally provides productModel and hardwareStr ("1.0" on the test unit); the main page hardwareStr instead contained the model name.

### Port telemetry

max_port_num=9; port arrays can contain 11 entries. Ignore padding. port_middle_num varies between pages and is not the physical port count.

| Object field | Meaning / normalization |
|---|---|
| port_info.state | Administrative enable flag |
| port_info.spd_cfg | Configured speed enumeration (0 disabled, 1 auto) |
| port_info.spd_act | Operational speed enumeration (0 down) |
| port_info.fc_cfg, fc_act | Configured/active flow control raw values; exact enum not verified |
| port_info.port_type | 0 RJ45, 1 SFP on tested device; additional combo types referenced by UI but untested |
| port_info.is_poe_port | PoE capability |
| port_info.is_uplink | Raw uplink flag; all zero on test device |
| port_info.rx_rate, tx_rate | Raw rate / 1000 = Mbps, or raw * 1000 = bits/s; UI displays zero if disabled or link down |
| poeCfg.power | Raw * 0.1 W; zero displayed as not powered |
| poeCfg.state | PoE enable flag |
| poeCfg.poePortNum | Eight PoE ports |
| loopPortConf.loopbackEnable | Global loop protection enabled |
| loopPortConf.ports | 0 normal, nonzero blocked when protection enabled; down link with zero displayed as not applicable |
| trunkConf.portStr_g1, portStr_g2 | Per-port LAG membership flags |

### Speed enum (verified rendering)

| Code | Mbps | Duplex / state |
|---:|---:|---|
| 0 | 0 | Down (operational) / disabled (configuration) |
| 1 | — | Auto; not a measured speed |
| 2 | 10 | Half |
| 3 | 10 | Full |
| 4 | 100 | Half |
| 5 | 100 | Full |
| 6 | 1000 | Full |
| 7 | 2500 | Full |
| 8 | 10000 | Full |

Unknown values must not be silently interpreted as a known speed.

## Basic packet counters: PortStatisticsRpm.htm

all_info.state, all_info.link_status use the same port indexing and enums. all_info.pkts is a flat array of four counters per physical port. For zero-based index i:

| Offset | Meaning |
|---|---|
| 4*i | TX good packets |
| 4*i+1 | TX failed packets |
| 4*i+2 | RX good packets |
| 4*i+3 | RX failed packets |

The UI confirms this order. Example observed values exceed signed 32-bit range; use unsigned 64-bit storage. Actual hardware counter width and wrap behavior are unverified. No bytes are exposed in this array. Refresh navigates to the same GET page; never call the clear-counter form.

## Detailed counters: PortStatisticsAllRpm.htm

GET query port=0..8 plus token from root g_tid. Response contains pkts_rx_info and pkts_tx_info, each length 21. The UI maps only the first ten indices:

| Index | Packet type |
|---:|---|
| 0 | Unicast |
| 1 | Multicast |
| 2 | Broadcast |
| 3 | Pause frames |
| 4 | Undersize (<64 bytes) |
| 5 | Oversize (>1518 bytes) |
| 6 | CRC errors |
| 7 | Fragments |
| 8 | Jabbers |
| 9 | Collisions |
| 10–20 | Unknown; do not export with guessed semantics |

All nine port pages were fetched successfully. Detailed counters do not necessarily reconcile with the basic good/failed counts: observed detailed sums differed substantially from basic counts. Do not derive totals by summation until semantics, reset epochs and rollover behavior are validated. Oversize counts alone are not proof of faulty traffic; tagged or larger frames may affect categorization. No cumulative byte counters have been confirmed. Integrating instantaneous throughput yields an estimate, not exact byte accounting.

## PoE: PoeConfigRpm.htm

globalConfig:
- system_power_limit, system_power_consumption, system_power_remain: divide by 10 for watts.
- system_power_limit_min/max: raw limits in the same scale (observed 10/1160).

portConfig arrays, length poe_port_num=8:

| Field | Meaning / conversion |
|---|---|
| state | 0 disabled, otherwise enabled |
| fastpoe | 0 disabled, otherwise enabled |
| pptlpoe | Perpetual PoE, 0 disabled, otherwise enabled |
| priority | 0 high, 1 medium, 2 low, other unknown |
| powerlimit | 330 auto; 40 Class 1; 70 Class 2; 154 Class 3; 300 Class 4; otherwise divide by 10 for watts |
| power | Divide by 10 for watts |
| current | mA; zero displayed as unavailable |
| voltage | Divide by 10 for volts; zero displayed as unavailable |
| pdclass | 0–4 correspond to Class 0–4; other values unknown |
| powerstatus | See table below |

poeVersion=2 and poe_bt_class_html=0 on tested unit. Other PoE variants are untested. Do not confuse form option values with telemetry enum values. Preserve raw values, distinguish auto from numeric limits, and avoid interpreting unavailable current/voltage as a measured zero.

| powerstatus | Meaning |
|---:|---|
| 0 | Not powered |
| 1 | Starting |
| 2 | Supplying power |
| 3 | Overload |
| 4 | Short circuit |
| 5 | Non-standard PD |
| 6 | Overvoltage |
| 7 | Undervoltage |
| 8 | Hardware fault |
| 9 | Overtemperature |

Other codes are unknown. Example: raw budget 1160, used 92 and remaining 1068 mean 116 W, 9.2 W and 106.8 W; raw voltage 539 and current 172 mean 53.9 V and 172 mA. Actual PoE temperatures are not exposed by this status enumeration.

## VLAN and topology

- MainRpm.htm qvlan_ds: state, portNum, portmask, vlanList, count, maxVids. Membership bit i corresponds to physical port i+1. Ignore zero VLAN padding.
- Vlan8021QRpm.htm qvlan_ds: state, portNum, vids, names, count, maxVids, tagMbrs, untagMbrs, lagIds, lagMbrs. Hexadecimal masks are valid JavaScript integers. Bit i represents port i+1. Preserve tagged and untagged masks separately; do not assume only one untagged membership.
- Vlan8021QPvidRpm.htm pvid_ds: state, portNum, vids, count, mbrs, pvids, lagIds, lagMbrs. pvids is per-port, mbrs per-VLAN. PVID is ingress classification, not necessarily proof of egress membership.
- PortSettingRpm.htm all_info: state, trunk_info, spd_cfg, spd_act, fc_cfg, fc_act, port_type, sfp_mode, combostp_state. Unknown enums remain raw.
- PortTrunkRpm.htm trunk_conf: maxTrunkNum=2, portNum=8, portNumPerTrunk=4, portReverse, portStr_g1/g2 (padded membership arrays). No configured LAG observed.
- PortIsolationRpm.htm portIso_conf: portNum, portStr_iso (range strings), trunk_info, trunk_seq, trunkNum, selPort_seq, selPortNum. Preserve raw strings; directional behavior not tested.
- PortMirrorRpm.htm: MirrEn, MirrPort, MirrMode, mirrMask, porttrunkid, mirr_info.ingress/egress. No enabled mirroring observed; do not modify these settings.
- LoopPreventionRpm.htm: lpEn (global enable).
- MacSearchRpm.htm: mac_ds.is_qvlan, macNum, mac_info[] with mac, vid, port. Initial page is empty; actual lookup and LAG port numbering need validation.

## Not established

CPU usage, RAM usage, actual temperature, cumulative octets, full FDB enumeration, counter widths and exact hardware counter reset semantics are not confirmed. Do not invent metrics or publish unsupported fields as zero.
