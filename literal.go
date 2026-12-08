package main

import (
 "encoding/json"
 "fmt"
 "regexp"
 "strconv"
 "strings"
 "unicode"
)

// Restricted parser for data literals, never executes JavaScript.
type parser struct { s string; i int }
func (p *parser) ws(){ for p.i<len(p.s) && unicode.IsSpace(rune(p.s[p.i])) { p.i++ } }
func (p *parser) take(c byte) bool { p.ws(); if p.i<len(p.s)&&p.s[p.i]==c {p.i++;return true};return false }
func (p *parser) word() string {p.ws(); start:=p.i; for p.i<len(p.s) {c:=p.s[p.i]; if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='_'||c=='$'||c=='-'){break};p.i++};return p.s[start:p.i]}
func (p *parser) quoted()(string,error){
 p.ws(); if p.i>=len(p.s){return "",fmt.Errorf("missing string")}
 q:=p.s[p.i];p.i++;var b strings.Builder
 for p.i<len(p.s){c:=p.s[p.i];p.i++;if c==q{return b.String(),nil};if c=='\\'{if p.i>=len(p.s){break};c=p.s[p.i];p.i++;switch c{case 'n':c='\n';case 'r':c='\r';case 't':c='\t';case '\\','\'','"','/':default:return "",fmt.Errorf("unsupported string escape")}};b.WriteByte(c)}
 return "",fmt.Errorf("unterminated string")
}
func (p *parser) value(depth int)(any,error){
 if depth>24{return nil,fmt.Errorf("literal too deep")};p.ws();if p.i>=len(p.s){return nil,fmt.Errorf("unexpected end")}
 switch p.s[p.i]{
 case '{':
  p.i++;m:=map[string]any{};if p.take('}'){return m,nil};for{p.ws();var k string;var e error;if p.i<len(p.s)&&(p.s[p.i]=='\''||p.s[p.i]=='"'){k,e=p.quoted()}else{k=p.word()};if e!=nil||k==""||!p.take(':'){return nil,fmt.Errorf("invalid object key")};v,e:=p.value(depth+1);if e!=nil{return nil,e};m[k]=v;if p.take('}'){return m,nil};if !p.take(','){return nil,fmt.Errorf("expected comma")};if p.take('}'){return m,nil}}
 case '[':
  p.i++;a:=[]any{};if p.take(']'){return a,nil};for{v,e:=p.value(depth+1);if e!=nil{return nil,e};a=append(a,v);if p.take(']'){return a,nil};if !p.take(','){return nil,fmt.Errorf("expected comma")};if p.take(']'){return a,nil}}
 case '"','\'':return p.quoted()
 default:
  w:=p.word();switch w{case "true":return true,nil;case "false":return false,nil;case "null":return nil,nil}
  base:=10;if strings.HasPrefix(w,"0x")||strings.HasPrefix(w,"0X"){base=0};n,e:=strconv.ParseUint(w,base,64);if e!=nil{return nil,fmt.Errorf("unsupported literal")};return n,nil
 }
}
func declaration(body,name string)(any,error){
 re:=regexp.MustCompile("\\bvar\\s+"+regexp.QuoteMeta(name)+"\\s*=\\s*")
 loc:=re.FindStringIndex(body);if loc==nil{return nil,fmt.Errorf("missing %s",name)}
 p:=parser{s:body[loc[1]:]};v,e:=p.value(0);if e!=nil{return nil,fmt.Errorf("%s: %w",name,e)};return v,nil
}
func decode(body,name string,dst any)error{v,e:=declaration(body,name);if e!=nil{return e};b,e:=json.Marshal(v);if e!=nil{return e};return json.Unmarshal(b,dst)}
