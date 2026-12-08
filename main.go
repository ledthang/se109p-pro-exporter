package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "log"
 "net/http"
 "os"
 "strings"
 "sync"
 "time"
)
type cache struct{ mu sync.RWMutex; snapshot *Snapshot; healthy bool }
func(c *cache) update(s Snapshot,e error){c.mu.Lock();defer c.mu.Unlock();c.healthy=e==nil;if e==nil{c.snapshot=&s}}
func(c *cache) read()(*Snapshot,bool){c.mu.RLock();defer c.mu.RUnlock();return c.snapshot,c.healthy}
func metrics(w http.ResponseWriter,s *Snapshot,ok bool){
 w.Header().Set("Content-Type","text/plain; version=0.0.4; charset=utf-8")
 emit:=func(name,labels string,v any){fmt.Fprintf(w,"se109p_%s%s %v\n",name,labels,v)}
 up:=0;if ok{up=1};emit("up","",up)
 if s==nil{return};emit("last_success_timestamp_seconds","",s.CollectedAt.Unix())
 if !ok{return}
 emit("uptime_seconds","",s.UptimeSeconds)
 speeds:=[]uint64{0,0,10,10,100,100,1000,2500,10000}
 for i:=0;i<9;i++{
  l:=fmt.Sprintf("{port=%q}",fmt.Sprint(i+1));p:=s.Ports;speed:=p.Spd_act[i];admin:=p.State[i]!=0;link:=admin&&speed>=2&&speed<=8
  a,b:=0,0;if admin{a=1};if link{b=1};emit("port_admin_up",l,a);emit("port_link_up",l,b)
  if speed<9&&speed!=1{emit("port_speed_bits_per_second",l,speeds[speed]*1000000)}
  rx,tx:=p.Rx_rate[i],p.Tx_rate[i];if !link{rx=0;tx=0};emit("port_receive_bits_per_second",l,rx*1000);emit("port_transmit_bits_per_second",l,tx*1000)
  for j,n:=range []string{"tx_good","tx_failed","rx_good","rx_failed"}{emit("port_"+n+"_packets_raw",l,s.Packets.Pkts[4*i+j])}
  for j,n:=range []string{"unicast","multicast","broadcast","pause","undersize","oversize","crc","fragments","jabbers","collisions"}{emit("port_rx_"+n+"_packets_raw",l,s.Details[i].RX[j]);emit("port_tx_"+n+"_packets_raw",l,s.Details[i].TX[j])}
 }
 emit("poe_budget_watts","",float64(s.PoEBudget.System_power_limit)/10);emit("poe_consumption_watts","",float64(s.PoEBudget.System_power_consumption)/10);emit("poe_remaining_watts","",float64(s.PoEBudget.System_power_remain)/10)
 for i:=0;i<8;i++{l:=fmt.Sprintf("{port=%q}",fmt.Sprint(i+1));p:=s.PoE;emit("port_poe_power_watts",l,float64(p.Power[i])/10);if p.Voltage[i]>0{emit("port_poe_voltage_volts",l,float64(p.Voltage[i])/10)};if p.Current[i]>0{emit("port_poe_current_amperes",l,float64(p.Current[i])/1000)};emit("port_poe_status_code",l,p.Powerstatus[i])}
}
func main(){
 target:=flag.String("target","","switch HTTP origin");user:=flag.String("username","","switch username");listen:=flag.String("listen","127.0.0.1:9876","HTTP listen address");interval:=flag.Duration("interval",60*time.Second,"full snapshot interval");timeout:=flag.Duration("timeout",5*time.Second,"per-request timeout");secret:=flag.String("password-file","","file containing switch password");flag.Parse()
 password:=os.Getenv("SE109P_PASSWORD");if *secret!=""{b,e:=os.ReadFile(*secret);if e!=nil{log.Fatal("cannot read password file")};password=strings.TrimRight(string(b),"\r\n")}
 if *user==""||password==""||*interval<10*time.Second||*timeout<=0{log.Fatal("username, password and valid intervals required")}
 client,e:=newClient(*target,*user,password,*timeout);if e!=nil{log.Fatal(e)}
 var c cache
 go func(){for{s,e:=client.collect();c.update(s,e);if e!=nil{log.Printf("collection failed: %v",e)};time.Sleep(*interval)}}()
 mux:=http.NewServeMux()
 mux.HandleFunc("/metrics",func(w http.ResponseWriter,r *http.Request){s,ok:=c.read();metrics(w,s,ok)})
 mux.HandleFunc("/api/v1/snapshot",func(w http.ResponseWriter,r *http.Request){s,ok:=c.read();w.Header().Set("Content-Type","application/json");if !ok{w.WriteHeader(http.StatusServiceUnavailable)};json.NewEncoder(w).Encode(struct{Healthy bool;Snapshot *Snapshot}{ok,s})})
 mux.HandleFunc("/healthz",func(w http.ResponseWriter,r *http.Request){_,ok:=c.read();if !ok{w.WriteHeader(503);fmt.Fprintln(w,"not ready");return};fmt.Fprintln(w,"ok")})
 server:=http.Server{Addr:*listen,Handler:mux,ReadHeaderTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second}
 log.Fatal(server.ListenAndServe())
}
