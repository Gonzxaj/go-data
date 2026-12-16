package config

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// CollectorIntervals are in seconds. Zero selects the default for that group.
type CollectorIntervals struct {
	CPUIntervalSec         int `json:"cpu_interval_sec,omitempty"`
	RAMIntervalSec         int `json:"ram_interval_sec,omitempty"`
	NetIntervalSec         int `json:"net_interval_sec,omitempty"`
	DiskIOIntervalSec      int `json:"disk_io_interval_sec,omitempty"`
	SocketsIntervalSec     int `json:"sockets_interval_sec,omitempty"`
	LoadIntervalSec        int `json:"load_interval_sec,omitempty"`
	ProcessesIntervalSec   int `json:"processes_interval_sec,omitempty"`
	TemperatureIntervalSec int `json:"temperature_interval_sec,omitempty"`
	DiskUsageIntervalSec   int `json:"disk_usage_interval_sec,omitempty"`
	DockerIntervalSec      int `json:"docker_interval_sec,omitempty"`
}

type Config struct {
	CollectorIntervals

	// Port is what the HTTP server listens on. Only needs setting explicitly
	// when network_mode: host is used (docker-compose's ports: mapping is
	// ignored in that mode, so this is the only way to pick the externally
	// visible port) — 9000 otherwise.
	Port int `json:"port,omitempty"`
	// ListenAddr is the interface to bind, e.g. "127.0.0.1" behind a TLS
	// reverse proxy; empty = all interfaces.
	ListenAddr string `json:"listen_addr,omitempty"`

	PprofEnabled bool   `json:"pprof_enabled"`
	PprofAddr    string `json:"pprof_addr,omitempty"`

	// UseInflux persists metrics to InfluxDB in addition to the in-memory
	// ring buffer. The memory buffer itself is not optional: /api/stats and
	// /api/history always read from it, since it's what makes the live
	// dashboard fast — there's no "memory off" mode.
	UseInflux bool   `json:"use_influx"`
	InfluxURL string `json:"influx_url"`
	Token     string `json:"token"`
	Bucket    string `json:"bucket"`
	Org       string `json:"org"`

	DiskMounts    []string `json:"disk_mounts,omitempty"` // empty = auto-discover
	DataDir       string   `json:"data_dir,omitempty"`
	DockerEnabled bool     `json:"docker_enabled"`

	SSHWatchEnabled bool   `json:"ssh_watch_enabled"`
	SSHLogPath      string `json:"ssh_log_path,omitempty"` // empty = auto-detect (/var/log/auth.log, /var/log/secure)

	ConnWatchEnabled bool   `json:"conn_watch_enabled"`
	ConnWatchAuto    bool   `json:"conn_watch_auto"`            // auto-discover watched ports from whatever is LISTENing on a non-loopback address; default true
	ConnWatchPorts   []int  `json:"conn_watch_ports,omitempty"` // extra ports to always watch, on top of auto-discovery (or instead of it, if conn_watch_auto is false)
	HostProcPath     string `json:"host_proc_path,omitempty"`   // empty = auto-detect ("/hostproc" if mounted, else "/proc")
	HostRootPath     string `json:"host_root_path,omitempty"`   // bind mount of the host's real "/", needed to read partition usage from inside a container; empty = auto-detect ("/hostfs" if mounted, else "" — native/non-container runs need no translation)

	// NetMonEnabled turns on the general network-connections monitor (all
	// ports, both directions, TCP+UDP) — a broader, decoupled sibling of
	// ConnWatch above, not a replacement for it.
	NetMonEnabled       bool `json:"netmon_enabled"`
	NetMonIntervalSec   int  `json:"netmon_interval_sec,omitempty"`   // 0 = default (10)
	NetMonForceFallback bool `json:"netmon_force_fallback"`           // force TCP-only proc/net/tcp visibility even if conntrack works (testing)
	NetMonIPHistoryCap  int  `json:"netmon_ip_history_cap,omitempty"` // 0 = default (10000)
	NetMonOutbound      bool `json:"netmon_outbound"`                 // also track connections this host initiates; default inbound only

	// AuthMode picks how the dashboard is protected:
	//   "none"    — open to anyone who can reach the port
	//   "basic"   — browser's HTTP Basic Auth popup, single AUTH_USER/AUTH_PASSWORD
	//   "session" — login page with multiple accounts (admin/viewer), stored in DataDir/users.db;
	//               AUTH_USER/AUTH_PASSWORD seed the first admin when there are no users yet
	// When unset, the legacy AuthEnabled flag decides: true → "basic", else
	// "session". "none" is never a default: it must be asked for explicitly.
	AuthMode     string `json:"auth_mode,omitempty"`
	AuthEnabled  bool   `json:"auth_enabled"` // deprecated: use AuthMode
	AuthUser     string `json:"auth_user,omitempty"`
	AuthPassword string `json:"auth_password,omitempty"`
}

// Load reads config.json for defaults, then lets environment variables
// (e.g. set in docker-compose.yml) override any of them — env vars win,
// since they're the per-deployment knob, while config.json stays as the
// baseline shipped with the image.
func Load() Config {
	cfg := Config{Port: 9000, DockerEnabled: true, DataDir: "./data", ConnWatchAuto: true, NetMonEnabled: true}
	if file, err := os.ReadFile("config.json"); err == nil {
		// a typo must not silently drop settings (auth_mode among them)
		if err := json.Unmarshal(file, &cfg); err != nil {
			log.Fatalf("config.json: %v", err)
		}
	}

	cfg.Port = envInt("PORT", cfg.Port)
	cfg.ListenAddr = envString("LISTEN_ADDR", cfg.ListenAddr)
	cfg.PprofEnabled = envBool("PPROF_ENABLED", cfg.PprofEnabled)
	cfg.PprofAddr = envString("PPROF_ADDR", cfg.PprofAddr)
	if cfg.PprofAddr == "" {
		cfg.PprofAddr = "127.0.0.1:6060"
	}
	if cfg.Port == 0 {
		cfg.Port = 9000
	}

	cfg.UseInflux = envBool("USE_INFLUX", cfg.UseInflux)
	cfg.InfluxURL = envString("INFLUX_URL", cfg.InfluxURL)
	cfg.Token = envString("INFLUX_TOKEN", cfg.Token)
	cfg.Bucket = envString("INFLUX_BUCKET", cfg.Bucket)
	cfg.Org = envString("INFLUX_ORG", cfg.Org)

	cfg.DiskMounts = envStringList("DISK_MOUNTS", cfg.DiskMounts)
	cfg.DataDir = envString("DATA_DIR", cfg.DataDir)
	cfg.DockerEnabled = envBool("DOCKER_ENABLED", cfg.DockerEnabled)

	cfg.CPUIntervalSec = envInterval("CPU_INTERVAL_SEC", cfg.CPUIntervalSec, 1)
	cfg.RAMIntervalSec = envInterval("RAM_INTERVAL_SEC", cfg.RAMIntervalSec, 1)
	cfg.NetIntervalSec = envInterval("NET_INTERVAL_SEC", cfg.NetIntervalSec, 1)
	cfg.DiskIOIntervalSec = envInterval("DISK_IO_INTERVAL_SEC", cfg.DiskIOIntervalSec, 1)
	cfg.SocketsIntervalSec = envInterval("SOCKETS_INTERVAL_SEC", cfg.SocketsIntervalSec, 1)
	cfg.LoadIntervalSec = envInterval("LOAD_INTERVAL_SEC", cfg.LoadIntervalSec, 5)
	cfg.ProcessesIntervalSec = envInterval("PROCESSES_INTERVAL_SEC", cfg.ProcessesIntervalSec, 5)
	cfg.TemperatureIntervalSec = envInterval("TEMPERATURE_INTERVAL_SEC", cfg.TemperatureIntervalSec, 10)
	cfg.DiskUsageIntervalSec = envInterval("DISK_USAGE_INTERVAL_SEC", cfg.DiskUsageIntervalSec, 30)
	cfg.DockerIntervalSec = envInterval("DOCKER_INTERVAL_SEC", cfg.DockerIntervalSec, 5)

	cfg.SSHWatchEnabled = envBool("SSH_WATCH_ENABLED", cfg.SSHWatchEnabled)
	cfg.SSHLogPath = envString("SSH_LOG_PATH", cfg.SSHLogPath)

	cfg.ConnWatchEnabled = envBool("CONN_WATCH_ENABLED", cfg.ConnWatchEnabled)
	cfg.ConnWatchAuto = envBool("CONN_WATCH_AUTO", cfg.ConnWatchAuto)
	cfg.ConnWatchPorts = envIntList("CONN_WATCH_PORTS", cfg.ConnWatchPorts)
	cfg.HostProcPath = envString("HOST_PROC_PATH", cfg.HostProcPath)
	cfg.HostRootPath = envString("HOST_ROOT_PATH", cfg.HostRootPath)

	cfg.NetMonEnabled = envBool("NETMON_ENABLED", cfg.NetMonEnabled)
	cfg.NetMonIntervalSec = envInt("NETMON_INTERVAL_SEC", cfg.NetMonIntervalSec)
	cfg.NetMonForceFallback = envBool("NETMON_FORCE_FALLBACK", cfg.NetMonForceFallback)
	cfg.NetMonIPHistoryCap = envInt("NETMON_IP_HISTORY_CAP", cfg.NetMonIPHistoryCap)
	cfg.NetMonOutbound = envBool("NETMON_OUTBOUND", cfg.NetMonOutbound)

	cfg.AuthMode = strings.ToLower(strings.TrimSpace(envString("AUTH_MODE", cfg.AuthMode)))
	cfg.AuthEnabled = envBool("AUTH_ENABLED", cfg.AuthEnabled)
	cfg.AuthUser = envString("AUTH_USER", cfg.AuthUser)
	cfg.AuthPassword = envString("AUTH_PASSWORD", cfg.AuthPassword)
	if cfg.AuthMode == "" {
		cfg.AuthMode = "session"
		if cfg.AuthEnabled {
			cfg.AuthMode = "basic"
		}
	}

	if cfg.DataDir == "" {
		cfg.DataDir = "./data"
	}
	if cfg.HostProcPath == "" {
		cfg.HostProcPath = "/proc"
		if _, err := os.Stat("/hostproc"); err == nil {
			cfg.HostProcPath = "/hostproc"
		}
	}
	if cfg.HostRootPath == "" {
		if _, err := os.Stat("/hostfs"); err == nil {
			cfg.HostRootPath = "/hostfs"
		}
	}
	return cfg
}

func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Fatalf("%s=%q: not a boolean (use true/false)", key, v)
	}
	return b
}

func envInterval(key string, value, def int) int {
	seconds := envInt(key, value)
	if seconds == 0 {
		return def
	}
	if seconds < 1 || int64(seconds) > int64(math.MaxInt64/time.Second) {
		log.Fatalf("%s=%d: expected a positive interval in seconds or 0 for default", key, seconds)
	}
	return seconds
}

func envInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		log.Fatalf("%s=%q: not an integer", key, v)
	}
	return n
}

// envStringList parses a comma-separated env var, e.g. "/,/data".
func envStringList(key string, def []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return def
	}
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// envIntList parses a comma-separated env var of ports, e.g. "25565,7777".
func envIntList(key string, def []int) []int {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return def
	}
	var out []int
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			continue
		}
		out = append(out, n)
	}
	return out
}
