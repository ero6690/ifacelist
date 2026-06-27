package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
)

type Address struct {
	Family string `json:"family"`
	CIDR   string `json:"cidr"`
}

type Interface struct {
	Name      string    `json:"name"`
	Index     int       `json:"index"`
	MTU       int       `json:"mtu"`
	Flags     string    `json:"flags"`
	Up        bool      `json:"up"`
	Loopback  bool      `json:"loopback"`
	Addresses []Address `json:"addresses"`
}

func Collect(upOnly bool) ([]Interface, error) {
	raw, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list interfaces: %w", err)
	}
	out := make([]Interface, 0, len(raw))
	for _, ni := range raw {
		if upOnly && ni.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := ni.Addrs()
		if err != nil {
			return nil, fmt.Errorf("addresses for %s: %w", ni.Name, err)
		}
		parsed := make([]Address, 0, len(addrs))
		for _, addr := range addrs {
			cidr := addr.String()
			parsed = append(parsed, Address{Family: familyOf(cidr), CIDR: cidr})
		}
		sort.Slice(parsed, func(i, j int) bool {
			if parsed[i].Family != parsed[j].Family {
				return parsed[i].Family < parsed[j].Family
			}
			return parsed[i].CIDR < parsed[j].CIDR
		})
		out = append(out, Interface{
			Name:      ni.Name,
			Index:     ni.Index,
			MTU:       ni.MTU,
			Flags:     flagsString(ni.Flags),
			Up:        ni.Flags&net.FlagUp != 0,
			Loopback:  ni.Flags&net.FlagLoopback != 0,
			Addresses: parsed,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func familyOf(cidr string) string {
	if strings.Contains(cidr, ":") {
		return "inet6"
	}
	return "inet"
}

func flagsString(f net.Flags) string {
	names := make([]string, 0, 6)
	if f&net.FlagUp != 0 {
		names = append(names, "up")
	}
	if f&net.FlagBroadcast != 0 {
		names = append(names, "broadcast")
	}
	if f&net.FlagLoopback != 0 {
		names = append(names, "loopback")
	}
	if f&net.FlagPointToPoint != 0 {
		names = append(names, "pointtopoint")
	}
	if f&net.FlagMulticast != 0 {
		names = append(names, "multicast")
	}
	if f&net.FlagRunning != 0 {
		names = append(names, "running")
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ",")
}

func WriteJSON(w io.Writer, items []Interface) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(items)
}

func WriteTable(w io.Writer, items []Interface) error {
	if _, err := fmt.Fprintln(w, "NAME         STATE  MTU    ADDRESSES"); err != nil {
		return err
	}
	for _, item := range items {
		state := "down"
		if item.Up {
			state = "up"
		}
		addrs := "-"
		if len(item.Addresses) > 0 {
			parts := make([]string, 0, len(item.Addresses))
			for _, addr := range item.Addresses {
				parts = append(parts, addr.CIDR)
			}
			addrs = strings.Join(parts, ",")
		}
		if _, err := fmt.Fprintf(w, "%-12s %-6s %-6d %s\n", item.Name, state, item.MTU, addrs); err != nil {
			return err
		}
	}
	return nil
}
