# go-data

A lightweight self-hosted monitoring system in Go (CPU, RAM, disk, network,
temperature, Docker, SSH attempts, connections). One binary, one
web dashboard, around 10 MB of RAM (static binary on `distroless/static`).

Docker image: `gonzxa/go-data`. Source: https://github.com/gonzxa/go-data

## Run it

Save this as `docker-compose.yml`, next to a `.env` file (below), and run
`docker compose up -d`. Dashboard: `http://localhost:19245`

```yaml
x-logging: &logging
  driver: json-file
  options:
    max-size: "10m"
    max-file: "3"

services:
  app:
    image: gonzxa/go-data:latest
    # Host networking so the conntrack netlink socket sees the HOST's
    # network namespace (all containers' traffic), not just this one.
    # Docker ignores `ports:` in this mode; PORT sets the listen port.
    network_mode: host
    cap_drop:
      - ALL
    cap_add:
      - NET_ADMIN        # conntrack netlink socket
      - DAC_READ_SEARCH  # auth.log, DMI, statfs under /hostfs
    security_opt:
      - no-new-privileges:true
    read_only: true
    tmpfs:
      - /tmp
    volumes:
      # No docker.sock here: the Docker tab goes through docker-proxy,
      # which only allows read-only GETs.
      - /var/log:/var/log:ro     # SSH watch
      - /proc:/hostproc:ro       # connection watch, processes, partitions
      - /:/hostfs:ro,rslave      # partition usage, host OS, RAM speed
      - app-data:/app/data       # users, event logs
    environment:
      - PORT=19245
      # Uncomment when only a reverse proxy / tunnel on this host should reach it.
      # - LISTEN_ADDR=127.0.0.1
      - USE_INFLUX=true
      # Compose DNS (influx:8086) is unreachable from host networking.
      - INFLUX_URL=http://localhost:19246
      - INFLUX_TOKEN=${INFLUXDB_ADMIN_TOKEN}
      - INFLUX_ORG=${INFLUXDB_ORG}
      - INFLUX_BUCKET=${INFLUXDB_BUCKET}
      - DOCKER_ENABLED=true
      - DOCKER_HOST=tcp://127.0.0.1:2375
      - SSH_WATCH_ENABLED=true
      - CONN_WATCH_ENABLED=true
      - CONN_WATCH_AUTO=true
      - NETMON_ENABLED=true
      - AUTH_MODE=${AUTH_MODE:-session}   # none | basic | session
      - AUTH_USER=${AUTH_USER}
      - AUTH_PASSWORD=${AUTH_PASSWORD}
    depends_on:
      # Wait until influx finishes its first-run setup + restart.
      influx:
        condition: service_healthy
      docker-proxy:
        condition: service_started
    restart: unless-stopped
    logging: *logging

  # Optional: see "Docker access" below.
  docker-proxy:
    image: tecnativa/docker-socket-proxy:0.3.0
    # Read-only API subset: container list/stats/inspect + /system/df.
    environment:
      - CONTAINERS=1
      - SYSTEM=1
      - POST=0
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
    ports:
      # Loopback only: Docker-published ports bypass ufw.
      - "127.0.0.1:2375:2375"
    restart: unless-stopped
    logging: *logging

  influx:
    image: influxdb:2.10.3
    ports:
      # Loopback only: Docker-published ports bypass ufw.
      - "127.0.0.1:19246:8086"
    volumes:
      - influx-data:/var/lib/influxdb2
      - influx-config:/etc/influxdb2
    environment:
      # INIT_* only apply on first start (empty influx-data volume).
      - DOCKER_INFLUXDB_INIT_MODE=setup
      - DOCKER_INFLUXDB_INIT_USERNAME=${INFLUXDB_USERNAME}
      - DOCKER_INFLUXDB_INIT_PASSWORD=${INFLUXDB_PASSWORD}
      - DOCKER_INFLUXDB_INIT_ORG=${INFLUXDB_ORG}
      - DOCKER_INFLUXDB_INIT_BUCKET=${INFLUXDB_BUCKET}
      - DOCKER_INFLUXDB_INIT_ADMIN_TOKEN=${INFLUXDB_ADMIN_TOKEN}
      - DOCKER_INFLUXDB_INIT_RETENTION=30d
    healthcheck:
      test: ["CMD", "influx", "ping"]
      interval: 5s
      timeout: 3s
      retries: 20
    restart: unless-stopped
    logging: *logging

volumes:
  app-data:
  influx-data:
  influx-config:
```

`.env`:

```bash
INFLUXDB_USERNAME=admin
INFLUXDB_PASSWORD=change-me-min-8-chars
INFLUXDB_ORG=my-org
INFLUXDB_BUCKET=metrics
# Generate with: openssl rand -hex 32
INFLUXDB_ADMIN_TOKEN=change-me-long-random-token

AUTH_MODE=session
AUTH_USER=admin
AUTH_PASSWORD=change-me-min-8-chars
```

Any of the host mounts (and `docker-proxy`, and InfluxDB) can be dropped if
you don't need that feature: the app degrades gracefully instead of
crashing. Replace every `change-me` before exposing it to the internet, and
put HTTPS in front (a reverse proxy or a tunnel).

## Docker access: proxy (optional, recommended)

The Docker tab only reads the Docker API, so there are two ways to give it
access:

- **Through `docker-proxy` (recommended).** The app talks to
  [docker-socket-proxy](https://github.com/Tecnativa/docker-socket-proxy)
  over `DOCKER_HOST=tcp://127.0.0.1:2375`, and the proxy only lets
  read-only `GET` requests for containers and system info through. Even if
  the app were compromised, it could not start, stop or create containers.
- **Mounting the socket directly.** Drop the `docker-proxy` service and
  `DOCKER_HOST`, and add `- /var/run/docker.sock:/var/run/docker.sock:ro`
  to the app's volumes. It works the same, but a `:ro` mount only protects
  the socket file, not the API: whoever controls the app gets full Docker
  access, which is root on the host.

The proxy is published on loopback only, so other processes on the host can
still read container info (names, env, labels) through it, but nothing on
the network can.

## Configuration (environment variables)

All settings can be set as environment variables in `docker-compose.yml`.
They override `config.json`, so you don't need to rebuild anything to
change behavior — just edit `environment:` and run `docker compose up -d`
again.

| Variable | What it does | Default |
|---|---|---|
| `USE_INFLUX` | Also persist metrics to InfluxDB (long-term history). Without it, metrics still work but only keep ~5 minutes in memory. | `false` |
| `INFLUX_URL` | InfluxDB URL. | — |
| `INFLUX_TOKEN` | InfluxDB auth token. | — |
| `INFLUX_ORG` | InfluxDB org. | — |
| `INFLUX_BUCKET` | InfluxDB bucket. | — |
| `PORT` | Port to listen on. | `9000` |
| `DOCKER_ENABLED` | Show the Docker containers tab. | `true` |
| `SSH_WATCH_ENABLED` | Log SSH login attempts (IP, user, success/fail) from the auth log. | `false` |
| `SSH_LOG_PATH` | Custom auth log path. Leave empty to auto-detect. | auto |
| `CONN_WATCH_ENABLED` | Log incoming connections (IP + port) — useful for game servers. | `false` |
| `CONN_WATCH_AUTO` | Auto-detect which ports to watch (anything listening on a public address, e.g. a game server) instead of listing them by hand. | `true` |
| `CONN_WATCH_PORTS` | Extra ports to always watch, comma-separated (e.g. `25565,7777`). | none |
| `NETMON_ENABLED` | Network monitor: every connection (all ports, TCP+UDP) via conntrack, with a `/proc/net` fallback. Needs `NET_ADMIN` and host networking to see other containers' traffic. | `true` |
| `NETMON_INTERVAL_SEC` | Network monitor poll interval. | `10` |
| `NETMON_OUTBOUND` | Also track connections this host initiates (default: inbound only). | `false` |
| `NETMON_IP_HISTORY_CAP` | Max remote IPs kept in the per-IP history. | `10000` |
| `DISK_MOUNTS` | Which mount points to show in the Disk tab, comma-separated. Empty = auto-detect. | auto |
| `DATA_DIR` | Where local logs (reboot history, SSH/connection events) are stored. | `./data` |
| `HOST_PROC_PATH` | `/proc` path used for connection watching, the CPU top-processes list, and partition detection. Auto-detects `/hostproc` if mounted. | auto |
| `HOST_ROOT_PATH` | Bind mount of the host's real `/`, used for partition usage, the host OS name and RAM speed. Auto-detects `/hostfs` if mounted. | auto |
| `DOCKER_HOST` | Docker API to read from: `tcp://host:port` (a read-only socket proxy, recommended) or `unix:///path`. | `unix:///var/run/docker.sock` |
| `LISTEN_ADDR` | Interface to bind, e.g. `127.0.0.1` behind a reverse proxy on the same host. | all |
| `AUTH_MODE` | `session` (login page, `admin`/`viewer` accounts), `basic` (single-user HTTP Basic Auth) or `none` (open; must be set explicitly). | `session` |
| `AUTH_USER` | `basic`: the username. `session`: the first admin, created only while there are no users. | — |
| `AUTH_PASSWORD` | `basic`: the password. `session`: that first admin's password (min. 8 chars). | — |

`SSH_WATCH_ENABLED` needs `/var/log` mounted read-only into the container.
`CONN_WATCH_ENABLED` needs the host's `/proc` mounted read-only (as
`/hostproc`). Partition usage needs the host's `/` mounted read-only (as
`/hostfs`). All three are already set up in the example above.

## API

All endpoints require login unless `AUTH_MODE=none` and return `application/json`. The
web dashboard is just a client of this same API — anything it shows, you can
query directly.

### `GET /api/stats`

The latest snapshot (same shape saved every second into the in-memory ring
buffer). `disks`/`disk_io`/`net`/`temp`/`processes` are arrays because a host
can have more than one of each.

```json
{
  "time": "2026-07-31T21:10:45Z",
  "cpu": { "usage_pct": 7.4, "user_pct": 4.8, "system_pct": 2.6, "iowait_pct": 0, "steal_pct": 0, "idle_pct": 92.6, "per_core": [7.2, 5.1] },
  "ram": { "total_kb": 32180436, "used_kb": 12707460, "available_kb": 20581740, "free_kb": 4077648, "cached_kb": 14396852, "buffers_kb": 998476, "used_pct": 39.5, "available_pct": 64.0, "free_pct": 12.7, "cache_pct": 44.7 },
  "swap": { "total_kb": 8388604, "used_kb": 0, "used_pct": 0, "present": true },
  "load": { "load1": 2.32, "load5": 2.25, "load15": 2.15, "normalized_pct": 19.3 },
  "disks": [{ "mount": "/", "device": "/dev/nvme0n1p2", "fs_type": "ext4", "total_bytes": 501809635328, "used_bytes": 234733932544, "avail_bytes": 241509900288, "used_pct": 46.8 }],
  "disk_io": [{ "device": "nvme0n1", "read_bps": 0, "write_bps": 12300, "read_iops": 0, "write_iops": 3.1, "latency_ms": 0.4 }],
  "net": [{ "name": "wlo1", "rx_bps": 104999.9, "tx_bps": 45984.7, "packets_ps": 183.5, "errors_ps": 0, "drops_ps": 0 }],
  "temp": [{ "zone": "thermal_zone0", "label": "x86_pkg_temp", "celsius": 54.0, "is_primary_cpu": true }],
  "sockets": { "tcp_in_use": 32, "tcp_orphan": 0, "tcp_time_wait": 60, "udp_in_use": 17, "total_used": 1811 },
  "processes": [{ "pid": 1234, "name": "chrome", "cpu_pct": 12.3 }]
}
```

### `GET /api/history?metric=<key>&points=60&of=<selector>`

Sparkline data, bucket-averaged over the ~5-minute in-memory window.

- `metric` — one of a fixed set of keys (see table below).
- `points` — how many buckets to return (default `60`).
- `of` — optional selector for per-mount/per-device/per-interface metrics
  (a mount path for `disk.*`, a device name for `disk_io.*`, an interface
  name for `net.*`, a thermal zone id for `temp.celsius`). Omit it and
  `disk.*` defaults to `/`, `disk_io.*`/`net.*` sum across all
  devices/interfaces (max for `disk_io.latency_ms`), and `temp.celsius`
  picks the primary CPU zone.

```json
{ "metric": "cpu.usage_pct", "points": [{ "time": 1753991400, "value": 7.4 }, { "time": 1753991405, "value": 8.1 }] }
```

Valid `metric` keys: `cpu.usage_pct`, `cpu.user_pct`, `cpu.system_pct`,
`cpu.iowait_pct`, `cpu.steal_pct`, `cpu.idle_pct`, `load.load1`,
`load.load5`, `load.load15`, `load.normalized_pct`, `ram.used_pct`,
`ram.available_pct`, `ram.free_pct`, `ram.cache_pct`, `swap.used_pct`,
`disk.used_pct`, `disk.avail_bytes`, `disk.total_bytes`,
`disk_io.read_bps`, `disk_io.write_bps`, `disk_io.read_iops`,
`disk_io.write_iops`, `disk_io.latency_ms`, `net.rx_bps`, `net.tx_bps`,
`net.packets_ps`, `net.errors_ps`, `net.drops_ps`, `temp.celsius`.

### `GET /api/host`

Static host info, read once at startup (hardware never changes at runtime).

```json
{
  "hostname": "myserver", "os_name": "Debian GNU/Linux", "os_version": "12", "kernel_version": "6.1.0-28-amd64",
  "architecture": "x86_64", "virtualization": "none", "cores_total": 12, "boot_time": "2026-07-31T13:22:21Z",
  "cpu_vendor": "AuthenticAMD", "cpu_model": "AMD Ryzen 5 7530U with Radeon Graphics", "cpu_mhz": 4547.9, "cpu_mhz_is_max": true,
  "ram_total_kb": 32180436, "ram_frequency_mhz": 0,
  "disks": [{ "device": "nvme0n1", "model": "MTFDKBA512QFM-1BD1AABHA", "size_bytes": 512110190592 }],
  "usb_devices": [{ "vendor_id": "0bda", "product_id": "b85c", "manufacturer": "Realtek", "product": "Bluetooth Radio" }]
}
```

### `GET /api/containers`

Docker containers with live resource usage. `containers` is an empty array (not an error) if `DOCKER_ENABLED` is off
(`"enabled": false`) or the Docker API isn't reachable (`"available": false`,
with the reason in `"error"`). An unreachable API is retried every
`docker_interval_sec`; `POST /api/containers/retry` retries right away and
returns the same shape.

```json
{ "containers": [{
  "id": "5b8a...", "name": "go-data-app-1", "image": "gonzxa/go-data:latest", "state": "running", "status": "Up 43 seconds",
  "ports": [{ "host_ip": "0.0.0.0", "host_port": 19245, "container_port": 9000, "proto": "tcp", "published": true }],
  "port_chips": [{ "label": "19245→9000/tcp", "published": true }],
  "size_rw_bytes": 0, "volume_usage_bytes": 284, "restart_count": 0, "health": "",
  "cpu_pct": 1.19, "mem_used_bytes": 11534336, "mem_limit_bytes": 16511410176, "mem_pct": 0.07,
  "block_read_bps": 0, "block_write_bps": 0, "net_rx_bps": 19548.7, "net_tx_bps": 33717.7
}], "enabled": true, "available": true }
```

### `GET /api/alarms`

System-level alarms only (CPU, RAM, disk, iowait/steal, temperature) —
container state isn't included here, it's shown directly in the Docker tab.

```json
{ "alarms": [{ "id": "cpu.usage", "metric": "cpu.usage_pct", "severity": "warn", "message": "CPU high", "value": 84.2, "since": "2026-07-31T21:00:00Z" }], "count": 1 }
```

### `GET /api/uptime/sessions`

Reboot history, most recent first, reconstructed from `/proc/uptime` boot
time changes (not from Netdata-style long-window chart reconstruction).

```json
{ "sessions": [{ "start": "2026-07-31T13:22:21Z", "end": null, "duration_seconds": 27384.5, "ongoing": true }] }
```

### `GET /api/security/ssh`

`enabled: false` (with an empty `events` array) if `SSH_WATCH_ENABLED` is off
or the auth log hasn't been found yet.

```json
{ "events": [{ "time": "2026-07-31T21:05:00Z", "ip": "45.83.66.10", "user": "admin", "action": "failed", "success": false, "detail": "..." }], "enabled": true }
```

`action` is one of `accepted`, `failed`, `invalid_user`, `closed`.

### `GET /api/security/connections`

`enabled: false` (with an empty `events` array) if `CONN_WATCH_ENABLED` is
off. One event per remote IP the first time it's seen connected to a
watched port (not repeated every poll while the connection stays open).

```json
{ "events": [{ "time": "2026-07-31T21:06:00Z", "ip": "190.2.3.4", "local_port": 25565 }], "enabled": true }
```

### `GET /api/network/*`

Network monitor endpoints (need `NETMON_ENABLED`). Each returns
`enabled: false` with an empty list when it is off.

| Endpoint | Returns |
|---|---|
| `GET /api/network/summary` | Active connections: TCP/UDP, inbound/outbound, unique IPs |
| `GET /api/network/connections` | Current connections |
| `GET /api/network/top?by=ip\|port&n=10` | Top remote IPs or ports by connection count |
| `GET /api/network/events?n=200` | Recent new-connection events |
| `GET /api/network/ip-history?n=200` | History of remote IPs seen |
| `GET /api/network/history?metric=<key>&points=60` | Sparkline data for network monitor metrics |
