# Native HTTP protocol

## Evidence and compatibility

Verified on Mercury SE109P Pro hardware 1.0, firmware 1.0.0 Build 20240611 Rel.38958, on 2026-12-08. Source: direct authenticated HTTP responses and the device's own JavaScript, not an official API contract. Examples are sanitized; no live credentials or network identifiers are included.

## Authentication

1. Obtain the firmware's public login JavaScript at GET /cryp_new.js. Its function named hex_md5 is misleading: it delegates to securityEncode, not MD5.
2. POST /logon.cgi with application/x-www-form-urlencoded fields username, password (firmware-transformed value), isIe=false, logon=登录. Do not send plain_password. ASCII username/password constraints observed in login UI: username 1–31 characters; password 5–31 characters.
3. Keep the returned SessionID cookie in an HTTP cookie jar. Use the same client for subsequent requests.
4. GET / (root frameset) and extract the numeric g_tid variable for requests needing a token.
5. Validate authenticated content by expected data objects. HTTP 200 alone is not proof of successful authentication.

### Password transformation

Use the key and lookup string from the installed firmware's cryp_new.js, rather than treating the function name as its algorithm. The observed key length is 15. For each position i up to max(password length, key length), use the character code of each string, substituting 187 for an absent character. XOR the two codes, take modulo lookup-string length, and append that character from the lookup string. ASCII inputs were sufficient for the successful test. JavaScript operates on UTF-16 code units; do not assume arbitrary Unicode support. The transformation is deterministic and replayable, not encryption or a secure password hash.

### Failure and session notes

Login page contains var logonInfo. Observed code 0 is the ordinary login page; 1 indicates incorrect credentials. UI also describes 2 user not allowed, 3 maximum users, 4 maximum concurrent users, 5 session timeout. One successful test returned Set-Cookie and SessionID; another returned no cookie but subsequent authenticated-looking responses. Source-IP affinity, server-side reuse, and concurrent login invalidation remain hypotheses, not established behavior. Browser requests sometimes returned the login page after navigating to statistics. Session lifetime and renewal require integration testing.

Reuse a session; serialize requests per device initially; reauthenticate only on confirmed expiry with bounded retries and backoff. Do not log the cookie, token, transformed password, or response bodies containing secrets.

## Verified endpoint inventory

All paths below were fetched using the native HTTP client unless marked otherwise.

| Method / path | Data or purpose |
|---|---|
| GET / | Frameset; g_tid token |
| GET /cryp_new.js | Login transformation |
| POST /logon.cgi | Authentication |
| GET /MainRpm.htm | info_ds, port_info, qvlan_ds, loopPortConf, trunkConf, poeCfg |
| GET /MainRpm.js | Main page rendering and metric conversions |
| GET /PortStatisticsRpm.htm | all_info basic packet counters |
| GET /PortStatisticsAllRpm.htm?port={index}&token={g_tid} | Detailed packet arrays; all nine ports fetched successfully |
| GET /SystemInfoRpm.htm | Identity, model, hardware and firmware |
| GET /PortSettingRpm.htm | Administrative and operational speed, flow control, port type |
| GET /Vlan8021QRpm.htm | VLAN IDs, names, tagged/untagged membership |
| GET /Vlan8021QPvidRpm.htm | PVID and membership |
| GET /PoeConfigRpm.htm | Global power budget and per-port power, current, voltage, status |
| GET /PoeConfigRpm.js | PoE unit conversions and enums |
| GET /MacSearchRpm.htm | MAC lookup form and result schema |
| GET /MacSearch.js | MAC search validation and rendering |
| GET /LoopPreventionRpm.htm | Global loop protection |
| GET /PortTrunkRpm.htm | LAG membership |
| GET /PortIsolationRpm.htm | Port isolation |
| GET /PortMirrorRpm.htm | Mirroring configuration |
| GET /menuList.js, /str_menu.js, /menu.js | Menu inventory and URL construction |
| GET /Top.htm, /Menu.htm | UI frames |

The menu appends .htm to page identifiers. Additional menu-discovered pages (not fetched for telemetry): IpSettingRpm, FixIpSettingRpm, UserAccountRpm, ConfigRpm, SystemRebootRpm, SystemResetRpm, fwupgradephase0, VlanMtuRpm, VlanPortBasicRpm, CableDiagRpm, QosBasicRpm, QosBandWidthControlRpm, QosStormControlRpm, SavingConfigRpm. No reason to crawl these indiscriminately.

Help URLs PortStatisticsHelpRpm.htm, PortStatisticsAllHelpRpm.htm and MacSearchHelpRpm.htm returned RemoteDisconnected; no help documentation was retrieved.

## On-demand MAC lookup (identified, not exercised)

The HTML form has no method attribute (GET by default), action /mac_address_search.cgi and fields txt_macAddress_search, txt_vid_search and token. MAC is mandatory; UI normalizes compact or hyphen-separated MACs to colon-separated form. VLAN validation references 1–4094; whether blank VLAN is accepted remains unknown. Result object mac_ds has is_qvlan, macNum and mac_info entries containing mac, vid and port. The UI supports multiple results and LAG display. The initial GET yielded zero entries and a dummy row. No full FDB enumeration endpoint has been verified. Test with a known authorized local MAC before implementing.

## Read-only boundary

Allowlist the telemetry GET pages and authentication POST. MAC lookup should remain opt-in until its behavior is validated. Never submit port_statistics_set.cgi (clear counters), main_poe_port_reset.cgi (power cycle), main_info_port_status_set.cgi, poe_global_config.cgi, poe_port_config.cgi, or any configuration, firmware upgrade, cable diagnostic, reboot/reset or save action. GET is not inherently safe on this device.

## Parsing

Responses contain JavaScript object literals rather than strict JSON: unquoted keys, single-quoted strings, hexadecimal masks, trailing commas, and padded arrays occur. Parse only expected data declarations without executing device JavaScript. Reject login pages, unexpected schemas, truncated payloads and out-of-range values. Use physical port count, not array length or port_middle_num. UI ports are 1-based; detail query port is zero-based.
