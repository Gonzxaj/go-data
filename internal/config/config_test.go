package config

import (
	"os"
	"testing"
)

func TestCollectorIntervals(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CPU_INTERVAL_SEC", "0")
	t.Setenv("RAM_INTERVAL_SEC", "0")
	t.Setenv("NET_INTERVAL_SEC", "0")
	t.Setenv("DISK_IO_INTERVAL_SEC", "0")
	t.Setenv("SOCKETS_INTERVAL_SEC", "0")
	t.Setenv("LOAD_INTERVAL_SEC", "0")
	t.Setenv("PROCESSES_INTERVAL_SEC", "0")
	t.Setenv("TEMPERATURE_INTERVAL_SEC", "0")
	t.Setenv("DISK_USAGE_INTERVAL_SEC", "0")
	t.Setenv("DOCKER_INTERVAL_SEC", "0")
	os.Unsetenv("DOCKER_INTERVAL_SEC")

	want := CollectorIntervals{
		CPUIntervalSec:         1,
		RAMIntervalSec:         1,
		NetIntervalSec:         1,
		DiskIOIntervalSec:      1,
		SocketsIntervalSec:     1,
		LoadIntervalSec:        5,
		ProcessesIntervalSec:   5,
		TemperatureIntervalSec: 10,
		DiskUsageIntervalSec:   30,
		DockerIntervalSec:      5,
	}
	if got := Load().CollectorIntervals; got != want {
		t.Fatalf("defaults = %+v, want %+v", got, want)
	}
	if err := os.WriteFile("config.json", []byte(`{"disk_io_interval_sec":3,"docker_interval_sec":7}`), 0600); err != nil {
		t.Fatal(err)
	}
	os.Unsetenv("DISK_IO_INTERVAL_SEC")
	t.Setenv("DOCKER_INTERVAL_SEC", "12")
	want.DiskIOIntervalSec = 3
	want.DockerIntervalSec = 12
	if got := Load().CollectorIntervals; got != want {
		t.Fatalf("overrides = %+v, want %+v", got, want)
	}
}
