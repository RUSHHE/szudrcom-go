package config

import (
	"testing"
	"time"
)

func TestParsePosixTZ(t *testing.T) {
	loc := parsePosixTZ("CST-8")
	if loc == nil {
		t.Fatal("expected non-nil location for CST-8")
	}
	name, offset := time.Date(2026, 12, 30, 0, 0, 0, 0, loc).Zone()
	if name != "CST" || offset != 8*3600 {
		t.Fatalf("unexpected zone: name=%q offset=%d", name, offset)
	}
}
