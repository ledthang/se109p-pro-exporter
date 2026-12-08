package main

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestLiteral(t *testing.T){
 var v struct{Masks []uint64; Names []string}
 if e:=decode("var data={masks:[0x1FF,4294967295,],names:['test'],};","data",&v);e!=nil||len(v.Masks)!=2||v.Masks[0]!=511||v.Masks[1]!=4294967295||v.Names[0]!="test"{t.Fatalf("decode: %+v %v",v,e)}
 if _,e:=declaration("var data={x:alert(1)}","data");e==nil{t.Fatal("accepted executable expression")}
}
func TestLogin(t *testing.T){
 logged:=false
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 switch r.URL.Path{
 case "/cryp_new.js":w.Write([]byte("function hex_md5(c){var b=\"abc\";var a=\"0123456789\";return securityEncode(c,b,a)}"))
 case "/logon.cgi":
  r.ParseForm();if r.Method!="POST"||r.Form.Get("password")!="000"||r.Form.Get("username")!="tester"{t.Error("invalid login form")};logged=true;http.SetCookie(w,&http.Cookie{Name:"SessionID",Value:"fake",Path:"/"})
 case "/":
  if _,e:=r.Cookie("SessionID");e!=nil||!logged{t.Error("missing login cookie")};w.Write([]byte("var g_tid=123;"))
 case "/MainRpm.htm":w.Write([]byte("var logonInfo = new Array(5,0,0);"))
 default:t.Error("unexpected endpoint")
 }
 }));defer server.Close()
 c,e:=newClient(server.URL,"tester","abc",time.Second);if e!=nil{t.Fatal(e)};if e=c.login();e!=nil||c.token!="123"{t.Fatalf("login: %v",e)}
 if _,e=c.get("/MainRpm.htm");e==nil||c.token!=""{t.Fatal("expiry not detected")}
}
func TestCache(t *testing.T){
 var c cache;c.update(Snapshot{CollectedAt:time.Now()},nil);c.update(Snapshot{},http.ErrServerClosed)
 s,ok:=c.read();if s==nil||ok{t.Fatal("lost last snapshot")}
 w:=httptest.NewRecorder();metrics(w,s,ok);if !strings.Contains(w.Body.String(),"se109p_up 0")||strings.Contains(w.Body.String(),"port_link"){t.Fatal(w.Body.String())}
}
func TestUptime(t *testing.T){n,e:=parseUptime("1 day - 2 hour - 3 min - 4 sec");if e!=nil||n!=93784{t.Fatalf("%d %v",n,e)}}

func TestGroupCache(t *testing.T){
 var c cache
 client:=&switchClient{}
 s:=Snapshot{CollectedAt:time.Now(),PoE:portPoE{State:make([]uint64,8),Power:make([]uint64,8),Current:make([]uint64,8),Voltage:make([]uint64,8),Pdclass:make([]uint64,8),Powerstatus:make([]uint64,8),Priority:make([]uint64,8)},PoEBudget:globalPoE{System_power_limit:1160}}
 c.group("poe",s,nil,time.Second,client)
 c.group("ports",Snapshot{},http.ErrServerClosed,time.Second,client)
 snap,ok,g,_:=c.view()
 if ok||g["ports"].Errors!=1||!g["poe"].Healthy{t.Fatal("incorrect group health")}
 w:=httptest.NewRecorder();metrics(w,snap,ok,g)
 if !strings.Contains(w.Body.String(),"se109p_poe_budget_watts 116")||strings.Contains(w.Body.String(),"port_link_up"){t.Fatal(w.Body.String())}
 c.group("poe",Snapshot{},http.ErrServerClosed,time.Second,client)
 snap,ok,g,_=c.view();w=httptest.NewRecorder();metrics(w,snap,ok,g)
 if strings.Contains(w.Body.String(),"poe_budget_watts")||snap.PoEBudget.System_power_limit!=1160{t.Fatal("stale cache handling")}
}
