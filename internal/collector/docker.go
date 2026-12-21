package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-data/internal/domain"
	"go/version"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const dockerSocket = "/var/run/docker.sock"

// DockerCollector talks to the Docker Engine API over its unix socket,
// polling on its own cadence (independent from the 1s system-metrics tick).
type DockerCollector struct {
	httpc         *http.Client
	oneShot       bool
	pinged        bool               // only touched by the Run goroutine
	kick          chan chan struct{} // Retry asks Run for an immediate refresh
	sizes         map[string]containerSizes
	lastSizeFetch time.Time

	mu         sync.RWMutex
	containers []domain.Container
	lastErr    error // nil once the API answered; set while it is unreachable

	prevStats    map[string]dockerPrevSample
	lastInspect  map[string]time.Time
	inspectCache map[string]inspectMeta
	volSizes     map[string]int64
	lastVolFetch time.Time
}

type dockerPrevSample struct {
	cpuTotal, systemTotal uint64
	blkRead, blkWrite     uint64
	netRx, netTx          uint64
	at                    time.Time
}

type inspectMeta struct {
	restartCount int
	health       string
}

// newDockerHTTPClient dials DOCKER_HOST when set — tcp://host:port for a
// read-only socket proxy, or unix:///path — else the local socket.
func newDockerHTTPClient() *http.Client {
	network, addr := "unix", dockerSocket
	if h := os.Getenv("DOCKER_HOST"); h != "" {
		if a, ok := strings.CutPrefix(h, "tcp://"); ok {
			network, addr = "tcp", a
		} else {
			addr = strings.TrimPrefix(h, "unix://")
		}
	}
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			},
		},
		Timeout: 5 * time.Second,
	}
}

// NewDockerCollector never fails: if the Docker API (or docker-proxy) isn't
// up yet, Run keeps pinging it every tick, so a boot race doesn't leave the
// Docker tab empty until the next restart.
func NewDockerCollector() *DockerCollector {
	return newDockerCollector(newDockerHTTPClient())
}

func newDockerCollector(client *http.Client) *DockerCollector {
	return &DockerCollector{
		httpc:        client,
		kick:         make(chan chan struct{}),
		sizes:        map[string]containerSizes{},
		prevStats:    map[string]dockerPrevSample{},
		lastInspect:  map[string]time.Time{},
		inspectCache: map[string]inspectMeta{},
		volSizes:     map[string]int64{},
		lastErr:      errors.New("connecting to the Docker API"),
	}
}

// Status reports whether the last poll reached the Docker API, and why not.
func (d *DockerCollector) Status() (ok bool, errMsg string) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.lastErr != nil {
		return false, d.lastErr.Error()
	}
	return true, ""
}

// Retry runs a refresh now (on the Run goroutine, so caches stay
// single-writer) and waits for it, unless ctx ends first.
func (d *DockerCollector) Retry(ctx context.Context) {
	done := make(chan struct{})
	select {
	case d.kick <- done:
	case <-ctx.Done():
		return
	}
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// setErr records the poll outcome; it logs only on transitions so a long
// outage doesn't print a line every tick.
func (d *DockerCollector) setErr(err error) {
	d.mu.Lock()
	prev := d.lastErr
	d.lastErr = err
	if err != nil {
		d.containers = nil
	}
	d.mu.Unlock()
	switch {
	case err != nil && (prev == nil || prev.Error() != err.Error()):
		log.Printf("docker: API unreachable, retrying every tick: %v", err)
	case err == nil && prev != nil:
		log.Printf("docker: connected")
	}
}

func (d *DockerCollector) get(path string, dst any) error {
	resp, err := d.httpc.Get("http://unix" + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("docker api %s: status %d", path, resp.StatusCode)
	}
	if dst == nil {
		// Only opt into one-shot stats when _ping advertises API 1.41 or newer.
		d.oneShot = version.Compare("go"+resp.Header.Get("API-Version"), "go1.41") >= 0
		_, err := io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

// Run polls the Docker API on the given cadence until ctx is cancelled.
func (d *DockerCollector) Run(ctx context.Context, tick time.Duration) {
	d.refresh()
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			d.refresh()
		case done := <-d.kick:
			d.refresh()
			close(done)
		}
	}
}

// Snapshot returns the latest containers list, safe for concurrent reads.
func (d *DockerCollector) Snapshot() []domain.Container {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make([]domain.Container, len(d.containers))
	copy(out, d.containers)
	return out
}

func (d *DockerCollector) refresh() {
	// (Re-)ping until it answers: it also re-detects the API version after
	// docker-proxy or the daemon comes back.
	if !d.pinged {
		if err := d.get("/_ping", nil); err != nil {
			d.setErr(fmt.Errorf("docker socket unreachable: %w", err))
			return
		}
		d.pinged = true
	}
	path := "/containers/json?all=true"
	fetchSizes := time.Since(d.lastSizeFetch) >= 15*time.Second
	if fetchSizes {
		path += "&size=true"
	}
	var items []containerListItem
	if err := d.get(path, &items); err != nil {
		d.pinged = false
		d.setErr(fmt.Errorf("list containers: %w", err))
		return
	}
	if fetchSizes {
		d.lastSizeFetch = time.Now()
	}

	if time.Since(d.lastVolFetch) > 15*time.Second {
		d.refreshVolumeSizes()
	}

	out := make([]domain.Container, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		seen[item.ID] = true
		if fetchSizes {
			d.sizes[item.ID] = item.containerSizes
		} else {
			item.containerSizes = d.sizes[item.ID]
		}
		out = append(out, d.buildContainer(item))
	}
	// drop per-container caches of removed containers, or they grow forever
	maps.DeleteFunc(d.sizes, func(id string, _ containerSizes) bool { return !seen[id] })
	maps.DeleteFunc(d.prevStats, func(id string, _ dockerPrevSample) bool { return !seen[id] })
	maps.DeleteFunc(d.lastInspect, func(id string, _ time.Time) bool { return !seen[id] })
	maps.DeleteFunc(d.inspectCache, func(id string, _ inspectMeta) bool { return !seen[id] })

	d.mu.Lock()
	d.containers = out
	d.mu.Unlock()
	d.setErr(nil)
}

func (d *DockerCollector) buildContainer(item containerListItem) domain.Container {
	name := item.name()
	ports := make([]domain.Port, 0, len(item.Ports))
	for _, p := range item.Ports {
		ports = append(ports, domain.Port{
			HostIP: p.IP, HostPort: p.PublicPort, ContainerPort: p.PrivatePort,
			Proto: p.Type, Published: p.PublicPort != 0,
		})
	}
	deduped := dedupePorts(ports)

	c := domain.Container{
		ID: item.ID, Name: name, Image: item.Image,
		State: item.State, Status: item.Status,
		Ports: deduped, PortChips: buildPortChips(deduped),
		SizeRwBytes: item.SizeRw,
	}

	if meta, ok := d.inspectCache[item.ID]; ok {
		c.RestartCount = meta.restartCount
		c.Health = meta.health
	}
	if item.State == "running" {
		d.attachLiveStats(&c, item.ID)
	}

	var volBytes int64
	var hasVol bool
	for _, m := range item.Mounts {
		if m.Type == "volume" {
			if size, ok := d.volSizes[m.Name]; ok {
				volBytes += size
				hasVol = true
			}
		}
	}
	if hasVol {
		c.VolumeUsageBytes = volBytes
	}

	if time.Since(d.lastInspect[item.ID]) > 15*time.Second {
		d.inspectOne(item.ID)
	}

	return c
}

func (d *DockerCollector) attachLiveStats(c *domain.Container, id string) {
	path := "/containers/" + id + "/stats?stream=false"
	if d.oneShot {
		path += "&one-shot=true"
	}
	var s containerStatsResp
	if err := d.get(path, &s); err != nil {
		return
	}

	now := time.Now()
	blkRead, blkWrite := s.blkioTotals()
	var netRx, netTx uint64
	for _, n := range s.Networks {
		netRx += n.RxBytes
		netTx += n.TxBytes
	}

	prev, ok := d.prevStats[id]
	d.prevStats[id] = dockerPrevSample{
		cpuTotal: s.CPUStats.CPUUsage.TotalUsage, systemTotal: s.CPUStats.SystemCPUUsage,
		blkRead: blkRead, blkWrite: blkWrite, netRx: netRx, netTx: netTx, at: now,
	}

	cpuDelta := float64(s.CPUStats.CPUUsage.TotalUsage - prevOr(ok, prev.cpuTotal))
	sysDelta := float64(s.CPUStats.SystemCPUUsage - prevOr(ok, prev.systemTotal))
	onlineCPUs := s.CPUStats.OnlineCPUs
	if onlineCPUs == 0 {
		onlineCPUs = 1
	}
	if ok && sysDelta > 0 && cpuDelta >= 0 {
		c.CPUPct = (cpuDelta / sysDelta) * float64(onlineCPUs) * 100
	}

	c.MemUsedBytes = s.MemoryStats.Usage - s.MemoryStats.cacheBytes()
	c.MemLimitBytes = s.MemoryStats.Limit
	if c.MemLimitBytes > 0 {
		c.MemPct = 100 * float64(c.MemUsedBytes) / float64(c.MemLimitBytes)
	}

	if ok {
		dSeconds := now.Sub(prev.at).Seconds()
		if dSeconds > 0 {
			if blkRead >= prev.blkRead {
				c.BlockReadBps = float64(blkRead-prev.blkRead) / dSeconds
			}
			if blkWrite >= prev.blkWrite {
				c.BlockWriteBps = float64(blkWrite-prev.blkWrite) / dSeconds
			}
			if netRx >= prev.netRx {
				c.NetRxBps = float64(netRx-prev.netRx) / dSeconds
			}
			if netTx >= prev.netTx {
				c.NetTxBps = float64(netTx-prev.netTx) / dSeconds
			}
		}
	}
}

func prevOr(ok bool, v uint64) uint64 {
	if !ok {
		return 0
	}
	return v
}

func (d *DockerCollector) inspectOne(id string) {
	d.lastInspect[id] = time.Now()
	var resp inspectResp
	if err := d.get("/containers/"+id+"/json", &resp); err != nil {
		return
	}
	meta := inspectMeta{restartCount: resp.RestartCount}
	if resp.State.Health != nil {
		meta.health = resp.State.Health.Status
	}
	d.inspectCache[id] = meta
}

func (d *DockerCollector) refreshVolumeSizes() {
	d.lastVolFetch = time.Now()
	var resp systemDFResp
	if err := d.get("/system/df", &resp); err != nil {
		return
	}
	sizes := map[string]int64{}
	for _, v := range resp.Volumes {
		if v.UsageData != nil {
			sizes[v.Name] = v.UsageData.Size
		}
	}
	d.volSizes = sizes
}

// ---- Docker Engine API response shapes (only the fields we use) ----

type containerSizes struct {
	SizeRw     int64 `json:"SizeRw"`
	SizeRootFs int64 `json:"SizeRootFs"`
}

type containerListItem struct {
	ID     string       `json:"Id"`
	Names  []string     `json:"Names"`
	Image  string       `json:"Image"`
	State  string       `json:"State"`
	Status string       `json:"Status"`
	Ports  []dockerPort `json:"Ports"`
	containerSizes
	Mounts []dockerMount `json:"Mounts"`
}

func (c containerListItem) name() string {
	if len(c.Names) == 0 {
		if len(c.ID) > 12 {
			return c.ID[:12]
		}
		return c.ID
	}
	n := c.Names[0]
	if len(n) > 0 && n[0] == '/' {
		return n[1:]
	}
	return n
}

type dockerPort struct {
	IP          string `json:"IP"`
	PrivatePort int    `json:"PrivatePort"`
	PublicPort  int    `json:"PublicPort"`
	Type        string `json:"Type"`
}

type dockerMount struct {
	Type string `json:"Type"`
	Name string `json:"Name"`
}

type containerStatsResp struct {
	CPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemCPUUsage uint64 `json:"system_cpu_usage"`
		OnlineCPUs     int    `json:"online_cpus"`
	} `json:"cpu_stats"`
	MemoryStats containerMemoryStats `json:"memory_stats"`
	BlkioStats  struct {
		IOServiceBytesRecursive []struct {
			Op    string `json:"op"`
			Value uint64 `json:"value"`
		} `json:"io_service_bytes_recursive"`
	} `json:"blkio_stats"`
	Networks map[string]struct {
		RxBytes uint64 `json:"rx_bytes"`
		TxBytes uint64 `json:"tx_bytes"`
	} `json:"networks"`
}

type containerMemoryStats struct {
	Usage uint64 `json:"usage"`
	Limit uint64 `json:"limit"`
	Stats struct {
		Cache             uint64 `json:"cache"`               // cgroup v1 fallback
		TotalInactiveFile uint64 `json:"total_inactive_file"` // cgroup v1
		InactiveFile      uint64 `json:"inactive_file"`       // cgroup v2
	} `json:"stats"`
}

// cacheBytes returns the reclaimable page-cache portion of Usage, mirroring
// the Docker CLI's own `docker stats` calculation: usage - inactive file
// cache, since raw cgroup memory.usage includes page cache from disk I/O
// (huge for something like a torrent client) that isn't "real" memory
// pressure. Checks cgroup v1's "total_inactive_file" first, then cgroup v2's
// "inactive_file", falling back to the older "cache" field, in that order.
func (m containerMemoryStats) cacheBytes() uint64 {
	switch {
	case m.Stats.TotalInactiveFile > 0 && m.Stats.TotalInactiveFile < m.Usage:
		return m.Stats.TotalInactiveFile
	case m.Stats.InactiveFile > 0 && m.Stats.InactiveFile < m.Usage:
		return m.Stats.InactiveFile
	case m.Stats.Cache > 0 && m.Stats.Cache < m.Usage:
		return m.Stats.Cache
	default:
		return 0
	}
}

func (s containerStatsResp) blkioTotals() (read, write uint64) {
	for _, e := range s.BlkioStats.IOServiceBytesRecursive {
		switch e.Op {
		case "Read", "read":
			read += e.Value
		case "Write", "write":
			write += e.Value
		}
	}
	return read, write
}

type inspectResp struct {
	RestartCount int `json:"RestartCount"`
	State        struct {
		Health *struct {
			Status string `json:"Status"`
		} `json:"Health"`
	} `json:"State"`
}

type systemDFResp struct {
	Volumes []struct {
		Name      string `json:"Name"`
		UsageData *struct {
			Size int64 `json:"Size"`
		} `json:"UsageData"`
	} `json:"Volumes"`
}
