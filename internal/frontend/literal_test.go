package frontend

import "testing"

func TestLiteralBulatPresisi(t *testing.T) {
	tokens, err := Lex("uji.un", "program \"X\"\n    cetak 9007199254740993\nselesai\n")
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var found bool
	var walk func(*Expr)
	walk = func(e *Expr) {
		if e == nil {
			return
		}
		if e.Kind == "number" {
			found = true
			if !e.Integer || e.IntValue != 9007199254740993 {
				t.Fatalf("literal kehilangan presisi: Integer=%v IntValue=%d", e.Integer, e.IntValue)
			}
		}
		walk(e.Left)
		walk(e.Right)
		for _, arg := range e.Args {
			walk(arg)
		}
		for _, item := range e.Items {
			walk(item)
		}
	}
	for _, st := range p.Body {
		walk(st.Expr)
	}
	if !found {
		t.Fatal("literal angka tidak ditemukan di AST")
	}
}

func TestLiteralBulatMelebihiBatas(t *testing.T) {
	tokens, err := Lex("uji.un", "program \"X\"\n    cetak 100000000000000000000\nselesai\n")
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	if _, err := Parse(tokens); err == nil {
		t.Fatal("ingin galat untuk literal bilangan bulat melebihi batas 64-bit")
	}
}

func TestLiteralDesimalTetapDidukung(t *testing.T) {
	tokens, err := Lex("uji.un", "program \"X\"\n    cetak 2.5\nselesai\n")
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	if _, err := Parse(tokens); err != nil {
		t.Fatalf("parse desimal: %v", err)
	}
}
