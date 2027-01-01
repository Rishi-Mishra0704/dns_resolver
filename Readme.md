# dns_resolver

A recursive DNS resolver and caching server in Go, built from raw bytes. No DNS library, and no 8.8.8.8 behind it: it starts at the root servers and works its way down to the answer.

I built it to learn what `net.LookupHost` hides.

```
$ go run . www.github.com
[answer] www.github.com CNAME github.com ttl=3600
[answer] github.com A 20.207.73.82 ttl=60
rcode: 0 ttl: 60
```

## What it does

- Builds and parses DNS packets by hand, including compressed names
- Follows referrals from the root, with or without glue records
- Follows CNAMEs, and shares one step limit across nested lookups so bad domains can't loop it
- Retries over TCP when a UDP reply is cut short, and tries the next server when one is down
- Runs as a UDP server that other programs can use
- Caches answers, "doesn't exist" replies, and which servers run which zone
- Does one lookup when many clients ask for the same name at once
- Comes with a Grafana dashboard for speed, latency and cache hit rate

## How a query is answered

```mermaid
flowchart TD
    A[Query arrives over UDP] --> B{In the cache?}
    B -- yes --> R[Reply]
    B -- no --> C{Someone already looking it up?}
    C -- yes --> W[Wait for their answer] --> R
    C -- no --> D[Ask the closest server we know, or the root]
    D --> E{What came back?}
    E -- referral --> F[Remember the zone's servers] --> D
    E -- CNAME elsewhere --> G[Switch to the new name] --> D
    E -- "answer, or doesn't exist" --> S[Store it] --> R
```

## Layout

| Folder | What's in it |
| --- | --- |
| `dns` | builds, parses and sends packets |
| `resolver` | follows referrals from the root, and remembers each zone's servers |
| `server` | the UDP server, its answer cache, and shared lookups |
| `metrics` | Prometheus metrics |
| `utils` | prints records |
| `cmd/loadgen` | the load generator |

`server` uses `resolver`, and `resolver` uses `dns`, never the other way round.

## Setup

You need:

- [Go](https://go.dev/dl/) 1.26.3 or newer
- [Docker](https://docs.docker.com/get-docker/), only for the Grafana dashboard
- A network that allows outgoing DNS (port 53, UDP and TCP). Some office and public networks block it

```
git clone https://github.com/Rishi-Mishra0704/dns_resolver.git
cd dns_resolver
go test ./...
```

Then check that it can reach the root servers:

```
go run . www.github.com
```

You should see a CNAME and an IP address. A timeout here usually means your network is blocking DNS.

## Run it

Look up a name directly:

```
go run . www.github.com
```

Run the server. It listens on `127.0.0.1:53`:

```
go run . serve
```

- **Linux and macOS:** port 53 usually needs root, so build it first with `go build -o resolver .` and run `sudo ./resolver serve`
- **Port already in use:** something else on your machine is serving DNS. Change `listenAddr` in `main.go` to another port, like `127.0.0.1:5300`, and pass the same address to the load generator with `-addr`

Ask it something from another terminal:

```
go run . ask www.github.com                                # any OS
Resolve-DnsName www.github.com -Server 127.0.0.1           # Windows
dig @127.0.0.1 www.github.com                              # Linux, macOS
```

## Test it

```
go test ./...
go test ./dns -fuzz=FuzzParse -fuzztime=30s
```

## Load test it

With the server running:

```
go run ./cmd/loadgen -qps 10000 -d 3m
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-qps` | 1000 | queries per second |
| `-d` | 1m | how long to run |
| `-workers` | 64 | sockets to use |
| `-addr` | 127.0.0.1:53 | server to test |

It warms the cache first, so the load stays on your server and not on other people's. Latency is counted from when a query should have been sent, so a stalled server can't hide its slow moments.

## Watch it

Start Prometheus and Grafana while the server is running:

```
docker compose up -d
```

Then open the dashboard at `localhost:3000/d/dns-resolver` (admin / admin).

## Known limits

This is a learning project, not something to run in production.

- No DNSSEC and no EDNS
- The server doesn't listen on TCP, so clients can't retry a reply that was cut short
- Only A, AAAA, NS and CNAME records are handled properly. Others, like MX, may come out broken
- Cached entries are never evicted, so memory only grows
- Nothing limits how many lookups clients can trigger

## Reading

- [RFC 1034](https://www.rfc-editor.org/rfc/rfc1034): how DNS works
- [RFC 1035](https://www.rfc-editor.org/rfc/rfc1035): the packet format
- [RFC 2308](https://www.rfc-editor.org/rfc/rfc2308): caching "doesn't exist"