# ifacelist

`ifacelist` is a small Go utility that prints network interfaces, their MTU, flags, and assigned addresses in a deterministic order. It is intended for environment audits and host inventories where the same input should produce the same table.

## Quick start

```sh
go install github.com/ero6690/ifacelist@latest
ifacelist --up-only
```

Sample output on a Linux host:

```text
NAME         STATE  MTU    ADDRESSES
eth0         up     1500   192.0.2.10/24,2001:db8::10/64
lo           up     65536  127.0.0.1/8,::1/128
```

Rows are sorted by interface name. Addresses are sorted by family (`inet` before `inet6`) and then by CIDR text.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--up-only` | `false` | Omit interfaces whose flags do not include `up`. |
| `--json` | `false` | Emit the same records as indented JSON. |

Exit codes are `0` for success, `1` for collection or write failures, and `2` for invalid flags.

## JSON output

```sh
ifacelist --json --up-only
```

```json
[
  {
    "name": "eth0",
    "index": 2,
    "mtu": 1500,
    "flags": "up,broadcast,multicast,running",
    "up": true,
    "loopback": false,
    "addresses": [
      {
        "family": "inet",
        "cidr": "192.0.2.10/24"
      }
    ]
  }
]
```

The JSON form is a top-level array. Field names and ordering are stable for scripts that compare snapshots.

## How it works

The collector calls `net.Interfaces`, then `Interface.Addrs` for each retained interface. Family classification is textual: a CIDR containing `:` is reported as `inet6`; otherwise it is `inet`. Flags are rendered as a comma-separated list in the order up, broadcast, loopback, pointtopoint, multicast, running.

No cgo and no third-party packages are used.

## Development

```sh
go test ./...
go vet ./...
gofmt -l .
```

The tests use fixture records rather than the host network, so they run in restricted CI containers.

## Limitations

The tool reports what the host kernel exposes. Names, indexes, MTU values, and address assignments can differ between namespaces and operating systems. It does not resolve DNS names or probe reachability.

## License

MIT. See `LICENSE`.
