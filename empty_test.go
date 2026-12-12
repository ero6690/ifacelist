package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteTableWithoutAddresses(t *testing.T) {
	var buf bytes.Buffer
	items := []Interface{{Name: "tun0", MTU: 1400}}
	if err := WriteTable(&buf, items); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "tun0") || !strings.Contains(out, "-") {
		t.Fatalf("missing placeholder row: %s", out)
	}
}
