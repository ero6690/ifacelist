package main

import (
	"bytes"
	"encoding/json"
	"net"
	"strings"
	"testing"
)

func TestFamilyOf(t *testing.T) {
	cases := []struct{ in, want string }{
		{"192.0.2.10/24", "inet"},
		{"2001:db8::1/64", "inet6"},
	}
	for _, tc := range cases {
		if got := familyOf(tc.in); got != tc.want {
			t.Fatalf("familyOf(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFlagsString(t *testing.T) {
	got := flagsString(net.FlagUp | net.FlagLoopback)
	if got != "up,loopback" {
		t.Fatalf("flagsString = %q", got)
	}
}

func TestWriteTable(t *testing.T) {
	items := []Interface{
		{Name: "lo", MTU: 65536, Up: true, Addresses: []Address{{Family: "inet", CIDR: "127.0.0.1/8"}}},
		{Name: "eth0", MTU: 1500, Up: false, Addresses: []Address{{Family: "inet6", CIDR: "2001:db8::1/64"}}},
	}
	var buf bytes.Buffer
	if err := WriteTable(&buf, items); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "lo") || !strings.Contains(out, "127.0.0.1/8") {
		t.Fatalf("missing loopback row: %s", out)
	}
	if !strings.Contains(out, "down") {
		t.Fatalf("missing down state: %s", out)
	}
}

func TestWriteJSONStable(t *testing.T) {
	items := []Interface{
		{Name: "eth0", MTU: 1500, Up: true, Addresses: []Address{{Family: "inet", CIDR: "192.0.2.10/24"}}},
	}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, items); err != nil {
		t.Fatal(err)
	}
	var decoded []Interface
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 1 || decoded[0].Name != "eth0" {
		t.Fatalf("unexpected payload: %s", buf.String())
	}
}
