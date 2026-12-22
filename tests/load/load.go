// Package load contains the scheduler and bounded metrics for the isolated RGS rig.
package load

import (
	"fmt"
	"math/bits"
	"sync"
	"time"
)

type profile struct {
	Name                                                   string
	Rate, Seconds, Replicas, Players, Tenants, Games, Rows int
	DelayMS, SlowMS, LossEvery, DuplicateEvery, LargeEvery int
	Warm                                                   bool
}

func configure(name string, rate, replicas int) (profile, error) {
	p := profile{Name: name, Rate: rate, Replicas: replicas, Seconds: 3, Tenants: 10, Games: 10, Rows: 1000, DelayMS: 50, LargeEvery: 100, Warm: true}
	if replicas != 1 && replicas != 2 && replicas != 4 || rate < 10 || rate > 10000 {
		return p, fmt.Errorf("invalid rate or replica count")
	}
	switch name {
	case "smoke", "step":
	case "cold":
		p.Warm = false
	case "long":
		p.LargeEvery = 1
	case "fault":
		p.LossEvery = 100
		p.DuplicateEvery = 10
	case "unlimited", "slow":
		p.SlowMS = 2000
	case "baseline", "stress", "soak":
		p.Rows = 1000000
		p.Seconds = 1800
		if name == "stress" {
			p.Seconds = 60
		}
		if name == "soak" {
			p.Seconds = 86400
		}
	default:
		return p, fmt.Errorf("unknown profile")
	}
	p.Players = 5 * rate
	return p, nil
}

// Arrivals are tied to the start time. A saturated client drops a slot instead
// of queuing it or moving the rest of the schedule behind a slow response.
func schedule(start time.Time, rate, n int, send func(int) bool) int {
	missed := 0
	for i := range n {
		due := start.Add(time.Duration(i) * time.Second / time.Duration(rate))
		if wait := time.Until(due); wait > 0 {
			time.Sleep(wait)
		}
		if time.Since(due) > 20*time.Millisecond || !send(i) {
			missed++
		}
	}
	return missed
}

// 64 buckets per power of two in microseconds. Report upper bounds.
type histogram struct {
	bins [64 * 40]int64
	n    int64
}

func (h *histogram) add(d time.Duration) {
	us := uint64(max(1, d.Microseconds()))
	shift := max(0, bits.Len64(us)-7)
	bucket := int(us>>shift) + shift*64
	h.bins[min(bucket, len(h.bins)-1)]++
	h.n++
}
func (h *histogram) percent(q int64) float64 {
	if h.n == 0 {
		return 0
	}
	rank := (h.n*q + 99) / 100
	for i, n := range h.bins {
		rank -= n
		if rank <= 0 {
			shift := max(0, i/64-1)
			return float64((i-shift*64+1)<<shift) / 1000
		}
	}
	return 0
}

type summary struct {
	N            int64
	P95ms, P99ms float64
}
type meter struct {
	mu     sync.Mutex
	times  map[string]*histogram
	counts map[string]int
}

func newMeter() *meter { return &meter{times: map[string]*histogram{}, counts: map[string]int{}} }
func (m *meter) record(key string, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := m.times[key]
	if h == nil {
		h = new(histogram)
		m.times[key] = h
	}
	h.add(d)
}
func (m *meter) inc(key string) {
	m.mu.Lock()
	m.counts[key]++
	m.mu.Unlock()
}
func (m *meter) report() (map[string]summary, map[string]int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := map[string]summary{}
	for k, h := range m.times {
		s[k] = summary{h.n, h.percent(95), h.percent(99)}
	}
	c := map[string]int{}
	for k, v := range m.counts {
		c[k] = v
	}
	return s, c
}

// Reject a new play on overload. Once a command may have committed, a
// subsequent admission refusal cannot cancel our obligation to resolve it.
func retry(code int, settlement bool, attempt int) bool {
	return code == 202 || code == 0 || code == -2 || code == 503 && (settlement || attempt > 0)
}
