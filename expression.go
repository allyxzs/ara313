package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

type parser struct { s string; i int; x float64 }

func compile(source string) (func(float64) float64, error) {
	source = strings.ReplaceAll(source, "π", "pi")
	check := &parser{s: source}
	if _, err := check.expression(); err != nil { return nil, err }
	check.space()
	if check.i != len(check.s) { return nil, fmt.Errorf("símbolo inesperado: %q", check.s[check.i]) }
	return func(x float64) float64 {
		p := &parser{s: source, x: x}
		v, err := p.expression()
		p.space()
		if err != nil || p.i != len(p.s) { return math.NaN() }
		return v
	}, nil
}

func (p *parser) space() { for p.i < len(p.s) && unicode.IsSpace(rune(p.s[p.i])) { p.i++ } }
func (p *parser) take(c byte) bool { p.space(); if p.i < len(p.s) && p.s[p.i] == c { p.i++; return true }; return false }
func (p *parser) expression() (float64, error) {
	v, err := p.term(); if err != nil { return 0, err }
	for { if p.take('+') { r,e:=p.term(); if e!=nil{return 0,e}; v+=r } else if p.take('-') { r,e:=p.term(); if e!=nil{return 0,e}; v-=r } else { return v,nil } }
}
func (p *parser) term() (float64, error) {
	v, err := p.unary(); if err != nil { return 0, err }
	for { if p.take('*') { r,e:=p.unary(); if e!=nil{return 0,e}; v*=r } else if p.take('/') { r,e:=p.unary(); if e!=nil{return 0,e}; v/=r } else { return v,nil } }
}
func (p *parser) unary() (float64, error) {
	if p.take('+') { return p.unary() }; if p.take('-') { v,e:=p.unary(); return -v,e }; return p.power()
}
func (p *parser) power() (float64, error) {
	v, err := p.primary(); if err != nil { return 0, err }
	if p.take('^') { r,e:=p.unary(); if e!=nil{return 0,e}; v=math.Pow(v,r) }; return v,nil
}
func (p *parser) primary() (float64, error) {
	p.space(); if p.take('(') { v,e:=p.expression(); if e!=nil{return 0,e}; if !p.take(')'){return 0,fmt.Errorf("faltou fechar parêntese")}; return v,nil }
	if p.i >= len(p.s) { return 0,fmt.Errorf("expressão incompleta") }
	c:=p.s[p.i]
	if (c>='0'&&c<='9') || c=='.' { start:=p.i; for p.i<len(p.s) && ((p.s[p.i]>='0'&&p.s[p.i]<='9')||p.s[p.i]=='.'||p.s[p.i]=='e'||p.s[p.i]=='E'||((p.s[p.i]=='+'||p.s[p.i]=='-')&&p.i>start&&(p.s[p.i-1]=='e'||p.s[p.i-1]=='E'))) { p.i++ }; return strconv.ParseFloat(p.s[start:p.i],64) }
	if unicode.IsLetter(rune(c)) { start:=p.i; for p.i<len(p.s)&&(unicode.IsLetter(rune(p.s[p.i]))||(p.s[p.i]>='0'&&p.s[p.i]<='9')) { p.i++ }; name:=strings.ToLower(p.s[start:p.i]); if name=="x" { return p.x,nil }; if name=="pi" { return math.Pi,nil }; if name=="e" { return math.E,nil }; if !p.take('(') { return 0,fmt.Errorf("use %s(valor) para funções matemáticas",name) }; arg,err:=p.expression(); if err!=nil{return 0,err}; if !p.take(')'){return 0,fmt.Errorf("faltou fechar a função %s",name)}; switch name { case "sin":return math.Sin(arg),nil; case "cos":return math.Cos(arg),nil; case "tan":return math.Tan(arg),nil; case "sqrt":return math.Sqrt(arg),nil; case "log":return math.Log(arg),nil; case "log10":return math.Log10(arg),nil; case "exp":return math.Exp(arg),nil; case "abs":return math.Abs(arg),nil; default:return 0,fmt.Errorf("função desconhecida: %s",name) } }
	return 0,fmt.Errorf("símbolo inesperado: %q",c)
}
