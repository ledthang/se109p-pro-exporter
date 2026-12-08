package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "log"
 "io"
 "net/http"
 "os"
 "strings"
 "sync"
 "time"
)
type groupStatus struct { Healthy bool; LastSuccess time.Time; DurationSeconds float64; Attempts, Errors uint64 }
type cache struct{ mu sync.RWMutex; snapshot *Snapshot; healthy bool; groups map[string]groupStatus; auth [3]uint64 }
func(c *cache) group(name string,s Snapshot,e error,d time.Duration,client *switchClient){
 c.mu.Lock();defer c.mu.Unlock()
 if c.groups==nil{c.groups=map[string]groupStatus{}}
 g:=c.groups[name];g.Attempts++;g.DurationSeconds=d.Seconds();g.Healthy=e==nil
 if e!=nil{g.Errors++}else{
  g.LastSuccess=s.CollectedAt
  var next Snapshot;if c.snapshot!=nil{next=*c.snapshot}
  switch name{case "ports":next.Ports=s.Ports;next.Packets=s.Packets;next.UptimeSeconds=s.UptimeSeconds;next.LoopStatus=s.LoopStatus;next.CollectedAt=s.CollectedAt
  case "poe":next.PoE=s.PoE;next.PoEBudget=s.PoEBudget
  case "details":next.Details=s.Details
  case "config":next.VLAN=s.VLAN;next.PVID=s.PVID;next.System=s.System;next.PortSettings=s.PortSettings;next.LAG=s.LAG;next.Isolation=s.Isolation;next.Mirroring=s.Mirroring;next.LoopProtection=s.LoopProtection}
  c.snapshot=&next
 }
 c.groups[name]=g;c.auth=[3]uint64{client.loginAttempts,client.loginFailures,client.expiries}
 c.healthy=true;for _,n:=range []string{"ports","poe","details","config"}{if !c.groups[n].Healthy{c.healthy=false}}
}
func(c *cache) view()(*Snapshot,bool,map[string]groupStatus,[3]uint64){c.mu.RLock();defer c.mu.RUnlock();g:=map[string]groupStatus{};for k,v:=range c.groups{g[k]=v};return c.snapshot,c.healthy,g,c.auth}
func(c *cache) poll(client *switchClient,intervals map[string]time.Duration){
 due:=map[string]time.Time{}
 for{for _,n:=range []string{"ports","poe","details","config"}{start:=time.Now();if start.Before(due[n]){continue};s,e:=client.collectGroup(n);c.group(n,s,e,time.Since(start),client);if e!=nil{log.Printf("%s collection failed: %v",n,e)};due[n]=start.Add(intervals[n]);if due[n].Before(time.Now()){due[n]=time.Now().Add(intervals[n])}}
 next:=time.Now().Add(time.Second);for _,d:=range due{if d.Before(next){next=d}};time.Sleep(time.Until(next))
 }
}
var version="dev"
type settings struct{Target,Username,Listen,PasswordFile,Timeout,PortsInterval,PoEInterval,DetailsInterval,ConfigInterval string}
func loadSettings(path string)(settings,error){var s settings;f,e:=os.Open(path);if e!=nil{return s,e};defer f.Close();d:=json.NewDecoder(io.LimitReader(f,65536));d.DisallowUnknownFields();e=d.Decode(&s);return s,e}

func(c *cache) update(s Snapshot,e error){c.mu.Lock();defer c.mu.Unlock();c.healthy=e==nil;if e==nil{c.snapshot=&s}}
func(c *cache) read()(*Snapshot,bool){c.mu.RLock();defer c.mu.RUnlock();return c.snapshot,c.healthy}
func metrics(w http.ResponseWriter,s *Snapshot,ok bool,groups ...map[string]groupStatus){
 w.Header().Set("Content-Type","text/plain; version=0.0.4; charset=utf-8")
 emit:=func(name,labels string,v any){fmt.Fprintf(w,"se109p_%s%s %v\n",name,labels,v)}
 up:=0;if ok{up=1};emit("up","",up)
 if s==nil{return};if !s.CollectedAt.IsZero(){emit("last_success_timestamp_seconds","",s.CollectedAt.Unix())}
 healthy:=func(n string)bool{if len(groups)>0{return groups[0][n].Healthy};return ok}
 if healthy("ports") { emit("uptime_seconds","",s.UptimeSeconds) }
 speeds:=[]uint64{0,0,10,10,100,100,1000,2500,10000}
 if healthy("ports"){for i:=0;i<9;i++{
  l:=fmt.Sprintf("{port=%q}",fmt.Sprint(i+1));p:=s.Ports;speed:=p.Spd_act[i];admin:=p.State[i]!=0;link:=admin&&speed>=2&&speed<=8
  a,b:=0,0;if admin{a=1};if link{b=1};emit("port_admin_up",l,a);if speed==0||speed>=2&&speed<=8{emit("port_link_up",l,b)}
  if speed<9&&speed!=1{emit("port_speed_bits_per_second",l,speeds[speed]*1000000)}
  rx,tx:=p.Rx_rate[i],p.Tx_rate[i];if !link{rx=0;tx=0};if speed==0||speed>=2&&speed<=8{emit("port_receive_bits_per_second",l,rx*1000);emit("port_transmit_bits_per_second",l,tx*1000)}
  for j,n:=range []string{"tx_good","tx_failed","rx_good","rx_failed"}{emit("port_"+n+"_packets_raw",l,s.Packets.Pkts[4*i+j])}
 }}
 if healthy("details"){for i:=0;i<9;i++{l:=fmt.Sprintf("{port=%q}",fmt.Sprint(i+1));for j,n:=range []string{"unicast","multicast","broadcast","pause","undersize","oversize","crc","fragments","jabbers","collisions"}{emit("port_rx_"+n+"_packets_raw",l,s.Details[i].RX[j]);emit("port_tx_"+n+"_packets_raw",l,s.Details[i].TX[j])}
 }}
 if healthy("poe"){emit("poe_budget_watts","",float64(s.PoEBudget.System_power_limit)/10);emit("poe_consumption_watts","",float64(s.PoEBudget.System_power_consumption)/10);emit("poe_remaining_watts","",float64(s.PoEBudget.System_power_remain)/10)
 for i:=0;i<8;i++{l:=fmt.Sprintf("{port=%q}",fmt.Sprint(i+1));p:=s.PoE;emit("port_poe_admin_enabled",l,p.State[i]);emit("port_poe_priority_code",l,p.Priority[i]);if p.Pdclass[i]<=4{emit("port_poe_pd_class",l,p.Pdclass[i])};emit("port_poe_power_watts",l,float64(p.Power[i])/10);if p.Voltage[i]>0{emit("port_poe_voltage_volts",l,float64(p.Voltage[i])/10)};if p.Current[i]>0{emit("port_poe_current_amperes",l,float64(p.Current[i])/1000)};emit("port_poe_status_code",l,p.Powerstatus[i])}
 }
 if healthy("ports"){if m,ok:=s.LoopStatus.(map[string]any);ok{if a,ok:=m["ports"].([]any);ok{for i,x:=range a{if i>=9{break};if v,ok:=x.(uint64);ok{emit("port_loop_status_code",fmt.Sprintf("{port=%q}",fmt.Sprint(i+1)),v)}}}}}
 if healthy("config"){if v,ok:=s.LoopProtection.(uint64);ok{emit("loop_protection_enabled","",v)}
 if v,ok:=s.PVID.(map[string]any);ok{if a,ok:=v["pvids"].([]any);ok{for i,x:=range a{if i>=9{break};if n,ok:=x.(uint64);ok{emit("port_pvid",fmt.Sprintf("{port=%q}",fmt.Sprint(i+1)),n)}}}}
 if m,ok:=s.VLAN.(map[string]any);ok{ids,_:=m["vids"].([]any);for _,mode:=range []string{"tagMbrs","untagMbrs"}{masks,_:=m[mode].([]any);for j,x:=range ids{if j>=len(masks){break};vid,vok:=x.(uint64);mask,mok:=masks[j].(uint64);if !vok||!mok||vid<1||vid>4094{continue};for i:=0;i<9;i++{if mask&(1<<i)!=0{emit("vlan_port_member",fmt.Sprintf("{port=%q,vlan=%q,mode=%q}",fmt.Sprint(i+1),fmt.Sprint(vid),map[string]string{"tagMbrs":"tagged","untagMbrs":"untagged"}[mode]),1)}}}}}
 if m,ok:=s.LAG.(map[string]any);ok{for j,k:=range []string{"portStr_g1","portStr_g2"}{if a,ok:=m[k].([]any);ok{for i,x:=range a{if i>=8{break};if v,ok:=x.(uint64);ok{emit("port_lag_membership_code",fmt.Sprintf("{port=%q,lag=%q}",fmt.Sprint(i+1),fmt.Sprint(j+1)),v)}}}}}
 }
}
func main(){
 config:=flag.String("config","","JSON config file");showVersion:=flag.Bool("version",false,"print version")
 target:=flag.String("target","","switch HTTP origin");user:=flag.String("username","","switch username");listen:=flag.String("listen","127.0.0.1:9876","HTTP listen address");interval:=flag.Duration("interval",0,"legacy interval override for all groups");timeout:=flag.Duration("timeout",5*time.Second,"per-request timeout");secret:=flag.String("password-file","","file containing switch password")
 ports:=flag.Duration("ports-interval",15*time.Second,"ports poll interval");poe:=flag.Duration("poe-interval",30*time.Second,"PoE poll interval");details:=flag.Duration("details-interval",60*time.Second,"detail poll interval");cfg:=flag.Duration("config-interval",300*time.Second,"configuration poll interval");flag.Parse()
 if *showVersion{fmt.Println(version);return}
 explicit:=map[string]bool{};flag.Visit(func(f *flag.Flag){explicit[f.Name]=true})
 if *config!=""{s,e:=loadSettings(*config);if e!=nil{log.Fatal("invalid config file: ",e)};for k,v:=range map[string]string{"target":s.Target,"username":s.Username,"listen":s.Listen,"password-file":s.PasswordFile,"timeout":s.Timeout,"ports-interval":s.PortsInterval,"poe-interval":s.PoEInterval,"details-interval":s.DetailsInterval,"config-interval":s.ConfigInterval}{if v!=""&&!explicit[k]{if e=flag.Set(k,v);e!=nil{log.Fatal("invalid config field ",k)}}}}
 password:=os.Getenv("SE109P_PASSWORD");if *secret!=""{b,e:=os.ReadFile(*secret);if e!=nil{log.Fatal("cannot read password file")};password=strings.TrimRight(string(b),"\r\n")}
 intervals:=map[string]time.Duration{"ports":*ports,"poe":*poe,"details":*details,"config":*cfg}
 if *interval!=0{for k:=range intervals{intervals[k]=*interval}}
 for _,d:=range intervals{if d<10*time.Second{log.Fatal("poll intervals must be at least 10s")}}
 if *user==""||password==""||*timeout<=0{log.Fatal("username, password and valid timeout required")}
 client,e:=newClient(*target,*user,password,*timeout);if e!=nil{log.Fatal(e)}
 var c cache
 go c.poll(client,intervals)
 mux:=http.NewServeMux()
 mux.HandleFunc("/metrics",func(w http.ResponseWriter,r *http.Request){s,ok,g,a:=c.view();metrics(w,s,ok,g);for n,v:=range g{l:=fmt.Sprintf("{group=%q}",n);h:=0;if v.Healthy{h=1};fmt.Fprintf(w,"se109p_group_up%s %d\nse109p_group_duration_seconds%s %f\nse109p_group_attempts_total%s %d\nse109p_group_errors_total%s %d\n",l,h,l,v.DurationSeconds,l,v.Attempts,l,v.Errors);if !v.LastSuccess.IsZero(){fmt.Fprintf(w,"se109p_group_last_success_timestamp_seconds%s %d\n",l,v.LastSuccess.Unix())}};fmt.Fprintf(w,"se109p_login_attempts_total %d\nse109p_login_failures_total %d\nse109p_session_expiries_total %d\n",a[0],a[1],a[2])})
 mux.HandleFunc("/api/v1/snapshot",func(w http.ResponseWriter,r *http.Request){s,ok,g,_:=c.view();w.Header().Set("Content-Type","application/json");if !ok{w.WriteHeader(http.StatusServiceUnavailable)};json.NewEncoder(w).Encode(struct{Healthy bool;Snapshot *Snapshot;Groups map[string]groupStatus}{ok,s,g})})
 mux.HandleFunc("/healthz",func(w http.ResponseWriter,r *http.Request){_,ok:=c.read();if !ok{w.WriteHeader(503);fmt.Fprintln(w,"not ready");return};fmt.Fprintln(w,"ok")})
 server:=http.Server{Addr:*listen,Handler:mux,ReadHeaderTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second}
 log.Fatal(server.ListenAndServe())
}
