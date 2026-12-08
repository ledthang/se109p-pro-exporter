package main

import (
 "fmt"
 "io"
 "net/http"
 "net/http/cookiejar"
 "net/url"
 "regexp"
 "strings"
 "time"
)

type switchClient struct{ base *url.URL; http *http.Client; user,password,token string; loginAttempts, loginFailures, expiries uint64; nextLogin time.Time }
func newClient(raw,user,password string,timeout time.Duration)(*switchClient,error){
 u,e:=url.Parse(raw);if e!=nil||u.Hostname()==""||(u.Scheme!="http"&&u.Scheme!="https")||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/"){return nil,fmt.Errorf("target must be an HTTP(S) origin")}
 jar,_:=cookiejar.New(nil)
 h:=&http.Client{Jar:jar,Timeout:timeout,CheckRedirect:func(r *http.Request,via []*http.Request)error{return http.ErrUseLastResponse}}
 return &switchClient{base:u,http:h,user:user,password:password},nil
}
func(c *switchClient) request(path string,form url.Values)(string,error){
 u:=*c.base;ref,e:=url.Parse(path);if e!=nil{return "",fmt.Errorf("invalid endpoint")};u.Path=ref.Path;u.RawQuery=ref.RawQuery
 method:="GET";var reader io.Reader;if form!=nil{method="POST";reader=strings.NewReader(form.Encode())}
 req,e:=http.NewRequest(method,u.String(),reader);if e!=nil{return "",fmt.Errorf("request creation failed")}
 req.Header.Set("Cache-Control","no-cache");req.Header.Set("Referer",c.base.String()+"/")
 if form!=nil{req.Header.Set("Content-Type","application/x-www-form-urlencoded")}
 r,e:=c.http.Do(req);if e!=nil{return "",fmt.Errorf("device request failed")};defer r.Body.Close()
 if r.StatusCode!=200{return "",fmt.Errorf("device HTTP %d",r.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(r.Body,1024*1024+1));if e!=nil||len(b)>1024*1024{return "",fmt.Errorf("invalid response size")};return string(b),nil
}
func encodePassword(password,key,table string)(string,error){
 if len(key)==0||len(table)==0{return "",fmt.Errorf("invalid encoder")}
 for _,r:=range password{if r>127{return "",fmt.Errorf("password must be ASCII")}}
 n:=len(password);if len(key)>n{n=len(key)};var b strings.Builder
 for i:=0;i<n;i++{x,y:=187,187;if i<len(password){x=int(password[i])};if i<len(key){y=int(key[i])};b.WriteByte(table[(x^y)%len(table)])};return b.String(),nil
}
var encoderRE=regexp.MustCompile("(?s)function\\s+hex_md5\\s*\\([^)]*\\)\\s*\\{\\s*var\\s+\\w+\\s*=\\s*\"([^\"]+)\"\\s*;\\s*var\\s+\\w+\\s*=\\s*\"([^\"]+)\"")
var tokenRE=regexp.MustCompile("\\bg_tid\\s*=\\s*[\"']?(\\d+)")
func(c *switchClient) login()(err error){
 if time.Now().Before(c.nextLogin){return fmt.Errorf("authentication backoff")};c.loginAttempts++;defer func(){if err!=nil{c.loginFailures++;c.nextLogin=time.Now().Add(30*time.Second)}else{c.nextLogin=time.Time{}}}()
 c.token="";jar,_:=cookiejar.New(nil);c.http.Jar=jar
 js,e:=c.request("/cryp_new.js",nil);if e!=nil{return e};m:=encoderRE.FindStringSubmatch(js);if len(m)!=3{return fmt.Errorf("unsupported login encoder")}
 encoded,e:=encodePassword(c.password,m[1],m[2]);if e!=nil{return e}
 _,e=c.request("/logon.cgi",url.Values{"username":{c.user},"password":{encoded},"isIe":{"false"},"logon":{"登录"}});if e!=nil{return e}
 root,e:=c.request("/",nil);if e!=nil{return e};m=tokenRE.FindStringSubmatch(root);if len(m)!=2||strings.Contains(root,"var logonInfo"){return fmt.Errorf("login not confirmed")};c.token=m[1];return nil
}
func(c *switchClient) get(path string)(string,error){
 b,e:=c.request(path,nil);if e!=nil{return "",e};if strings.Contains(b,"var logonInfo"){c.token="";c.expiries++;return "",fmt.Errorf("session expired")};return b,nil
}
