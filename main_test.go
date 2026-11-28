package main

import (
	"strings"
	"testing"
)

func TestCpGIslands(t *testing.T) {
	seq := strings.Repeat("CG", 150)
	got := islands(seq, 100, 100)
	if len(got) == 0 || got[0].GC < 50 {
		t.Fatalf("unexpected %+v", got)
	}
}
