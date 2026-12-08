package main

import (
 "fmt"
 "strconv"
 "regexp"
 "time"
)

type portInfo struct {
 State, Spd_act, Rx_rate, Tx_rate []uint64
}
type basicInfo struct { Pkts []uint64 }
type globalPoE struct { System_power_limit, System_power_consumption, System_power_remain uint64 }
type portPoE struct { State, Power, Current, Voltage, Pdclass, Powerstatus, Priority, Powerlimit []uint64 }
type Snapshot struct {
 CollectedAt time.Time
 UptimeSeconds uint64
 Ports portInfo
 Packets basicInfo
 PoEBudget globalPoE
 PoE portPoE
 Details []Detail
 VLAN, PVID any
 System, PortSettings, LAG, Isolation, Mirroring, LoopProtection any
 LoopStatus any
}
type Detail struct { RX, TX []uint64 }
var uptimeRE=regexp.MustCompile("^(\\d+) day - (\\d+) hour - (\\d+) min - (\\d+) sec$")
func parseUptime(s string)(uint64,error){
 m:=uptimeRE.FindStringSubmatch(s);if len(m)!=5{return 0,fmt.Errorf("invalid uptime")}
 var n uint64;for i,k:=range []uint64{86400,3600,60,1}{v,e:=strconv.ParseUint(m[i+1],10,32);if e!=nil{return 0,e};n+=v*k};return n,nil
}
func trim(a *[]uint64,n int)error{if len(*a)<n{return fmt.Errorf("short array")};*a=(*a)[:n];return nil}
func(c *switchClient) collectGroup(group string)(Snapshot,error){
 var s Snapshot
 if c.token==""{if e:=c.login();e!=nil{return s,e}}
 var b string;var e error
 switch group {
 case "ports":
 b,e=c.get("/MainRpm.htm");if e!=nil{return s,e}
 var count uint64;if e=decode(b,"max_port_num",&count);e!=nil||count!=9{return s,fmt.Errorf("unsupported port count")}
 var info struct{WorkTime []string};if e=decode(b,"info_ds",&info);e!=nil||len(info.WorkTime)!=1{return s,fmt.Errorf("invalid identity")}
 s.UptimeSeconds,e=parseUptime(info.WorkTime[0]);if e!=nil{return s,e}
 if e=decode(b,"port_info",&s.Ports);e!=nil{return s,e}
 for _,a:=range []*[]uint64{&s.Ports.State,&s.Ports.Spd_act,&s.Ports.Rx_rate,&s.Ports.Tx_rate}{if e=trim(a,9);e!=nil{return s,e}}
 s.LoopStatus,e=declaration(b,"loopPortConf");if e!=nil{return s,e}
 b,e=c.get("/PortStatisticsRpm.htm");if e!=nil{return s,e};if e=decode(b,"all_info",&s.Packets);e!=nil{return s,e};if e=trim(&s.Packets.Pkts,36);e!=nil{return s,e}
 case "poe":
 b,e=c.get("/PoeConfigRpm.htm");if e!=nil{return s,e};if e=decode(b,"globalConfig",&s.PoEBudget);e!=nil{return s,e};if e=decode(b,"portConfig",&s.PoE);e!=nil{return s,e}
 for _,a:=range []*[]uint64{&s.PoE.State,&s.PoE.Power,&s.PoE.Current,&s.PoE.Voltage,&s.PoE.Pdclass,&s.PoE.Powerstatus,&s.PoE.Priority,&s.PoE.Powerlimit}{if e=trim(a,8);e!=nil{return s,e}}
 case "details":
 for i:=0;i<9;i++{b,e=c.get(fmt.Sprintf("/PortStatisticsAllRpm.htm?port=%d&token=%s",i,c.token));if e!=nil{return s,e};var d Detail;if e=decode(b,"pkts_rx_info",&d.RX);e!=nil{return s,e};if e=decode(b,"pkts_tx_info",&d.TX);e!=nil{return s,e};if e=trim(&d.RX,10);e!=nil{return s,e};if e=trim(&d.TX,10);e!=nil{return s,e};s.Details=append(s.Details,d)}
 case "config":
 b,e=c.get("/Vlan8021QRpm.htm");if e!=nil{return s,e};s.VLAN,e=declaration(b,"qvlan_ds");if e!=nil{return s,e}
 b,e=c.get("/Vlan8021QPvidRpm.htm");if e!=nil{return s,e};s.PVID,e=declaration(b,"pvid_ds");if e!=nil{return s,e}
 for _,v:=range []struct{path,name string;dst *any}{
 {"/SystemInfoRpm.htm","info_ds",&s.System},{"/PortSettingRpm.htm","all_info",&s.PortSettings},{"/PortTrunkRpm.htm","trunk_conf",&s.LAG},{"/PortIsolationRpm.htm","portIso_conf",&s.Isolation},{"/PortMirrorRpm.htm","mirr_info",&s.Mirroring},{"/LoopPreventionRpm.htm","lpEn",&s.LoopProtection},
 }{b,e=c.get(v.path);if e!=nil{return s,e};*v.dst,e=declaration(b,v.name);if e!=nil{return s,e};if v.name=="mirr_info"{m:=map[string]any{"mirr_info":*v.dst};for _,k:=range []string{"MirrEn","MirrPort","MirrMode","mirrMask","porttrunkid"}{m[k],e=declaration(b,k);if e!=nil{return s,e}};*v.dst=m}}
 default:return s,fmt.Errorf("unknown collection group")
 }
 s.CollectedAt=time.Now().UTC();return s,nil
}
