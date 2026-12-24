// Package memlimit sets the soft limit of the memory of the program (the
// garbage collector's: runtime/debug.SetMemoryLimit) of the memory it has:
// GOMEMLIMIT when it is set — the runtime reads it at its start only, so one
// set by the configuration (app.yml) is applied here —, else a share of the
// limit of its container (cgroup v2 memory.max, v1 memory.limit_in_bytes):
// RVQ_MEMLIMIT_RATIO of it (0.8 by default; "off" none). The collector then
// works before the container's limit kills the program, not after.
package memlimit

import (
	"fmt"
	"math"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

// DefaultRatio is the share of the container's limit set as the soft
// limit: the rest for what is not the Go heap (its stacks, its processes).
const DefaultRatio = 0.8

// cgroupFiles are the files of the limit of the memory of a container: v2's,
// v1's.
var cgroupFiles = []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"}

// Container is the limit of the memory of the container the program runs
// in (bytes), 0 of none (none set, "max", not Linux).
func Container() int64 { return containerOf(cgroupFiles) }

func containerOf(files []string) int64 {
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		s := strings.TrimSpace(string(data))
		if s == "max" {
			return 0
		}
		n, err := strconv.ParseInt(s, 10, 64)
		// v1 says no limit by a huge number (a page short of MaxInt64)
		if err != nil || n <= 0 || n >= 1<<60 {
			return 0
		}
		return n
	}
	return 0
}

// Apply sets the soft limit (see the package): the limit set (bytes, 0
// none) and where it came from ("GOMEMLIMIT", "cgroup", "").
func Apply() (int64, string, error) {
	if v := strings.TrimSpace(os.Getenv("GOMEMLIMIT")); v != "" {
		if strings.EqualFold(v, "off") {
			return 0, "", nil
		}
		n, err := ParseGo(v)
		if err != nil {
			return 0, "", fmt.Errorf("memlimit: GOMEMLIMIT: %w", err)
		}
		debug.SetMemoryLimit(n)
		return n, "GOMEMLIMIT", nil
	}
	ratio := DefaultRatio
	if v := strings.TrimSpace(os.Getenv("RVQ_MEMLIMIT_RATIO")); v != "" {
		if strings.EqualFold(v, "off") {
			return 0, "", nil
		}
		r, err := strconv.ParseFloat(v, 64)
		if err != nil || r <= 0 || r > 1 {
			return 0, "", fmt.Errorf("memlimit: RVQ_MEMLIMIT_RATIO: %q (0 to 1, or off)", v)
		}
		ratio = r
	}
	c := Container()
	if c == 0 {
		return 0, "", nil
	}
	n := int64(math.Floor(float64(c) * ratio))
	debug.SetMemoryLimit(n)
	return n, "cgroup", nil
}

// ParseGo is a size as GOMEMLIMIT is written: a number of bytes, of a
// suffix B, KiB, MiB, GiB, TiB.
func ParseGo(s string) (int64, error) {
	s = strings.TrimSpace(s)
	units := []struct {
		suffix string
		mult   int64
	}{{"TiB", 1 << 40}, {"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}, {"B", 1}}
	mult := int64(1)
	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			s, mult = strings.TrimSpace(strings.TrimSuffix(s, u.suffix)), u.mult
			break
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 || n > math.MaxInt64/mult {
		return 0, fmt.Errorf("a size: %q", s)
	}
	return n * mult, nil
}
