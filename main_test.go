package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMO(t *testing.T) {
	b := encodeMO(map[string]string{"b": "乙", "a": "甲"})
	if le.Uint32(b) != 0x950412de || le.Uint32(b[8:]) != 2 || string(b[60:]) != "a\x00b\x00甲\x00乙\x00" {
		t.Fatal("MO encoding")
	}
}
func TestReject(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wax_heads.pck")
	before := []byte("incompatible pack")
	must(os.WriteFile(p, before, 0644))
	defer func() {
		if recover() == nil {
			t.Fatal("accepted invalid pack")
		}
		b, e := os.ReadFile(p)
		if e != nil || !bytes.Equal(b, before) {
			t.Fatal("modified original")
		}
	}()
	apply(p, "install")
}
func TestRestore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Wax Heads.pck")
	backup := p + ".waxcn-original"
	must(os.WriteFile(p, []byte("patched"), 0644))
	must(os.WriteFile(backup, []byte("original"), 0644))
	want := digest(backup)
	must(os.WriteFile(p+".waxcn-receipt", []byte(want+" "+digest(p)), 0644))
	apply(locate(filepath.Dir(p)), "restore")
	if digest(p) != want {
		t.Fatal("restore failed")
	}
}
