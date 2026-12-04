# homelab-status

A small Go service that tells you whether the services on your homelab are
actually answering. It serves a plain HTML dashboard at `/` and the same data as
JSON at `/status.json`.

## Why it exists

I run a handful of services on a Proxmox node at home: a todo list, an Anki
sync server, Pi-hole, a reverse proxy, and a notification server. When something
breaks I find out because a task failed to save, not because something told me.
That is the wrong order of events.

This puts one page in front of all of them. It is the first thing I open when
something feels off, and the thing I point at when I am asked whether the lab
is healthy.

## What it does

- Checks every service in `config.json` with a plain HTTP GET, concurrently
- Treats any HTTP response below 500 as up. A 403 from a proxy or a 404 from a
  service with no root route still proves the process is listening, and that is
  the thing worth knowing
- Gives every request a timeout, so a hung service shows as down instead of
  hanging the dashboard
- Reports the latency of each check

## Running it

```sh
go build -o homelab-status ./cmd/homelab-status
./homelab-status -config config.json -addr :8080
```

Then open http://localhost:8080/.

To check once and exit, which is what you want in a cron job or a health check:

```sh
./homelab-status -once -config config.json
```

It exits non-zero when anything is down, so it works as a monitoring check.

Flags: `-addr`, `-config`, `-timeout`, `-once`.

## Configuration

`config.json` is a list of targets:

```json
[
  { "name": "vikunja", "url": "http://192.168.1.108:3456/" }
]
```

## Tests

```sh
go test ./...
```

The checker tests cover the cases that actually matter: a 403 counts as up, a 500
counts as down, an unreachable host is reported as down rather than hanging, a
malformed URL is rejected, and concurrent checks keep the order of the input.

## What I would do differently

- The dashboard reloads nothing. I would add a small SSE stream so it updates
  without a refresh, but I wanted the first version to be one dependency free
  binary that starts in under a second
- Checks are on demand, so a load balancer in front of it would see every check
  twice. Caching the last result for a few seconds would fix that
- I would add TLS and put it behind the reverse proxy instead of serving plain
  HTTP on the LAN
- The target list is a file on disk. Watching it and reloading on change would
  save a restart
