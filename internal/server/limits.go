package server

import "sync"

// Limits apply per API replica. Settlement has a separate budget so a slow
// operator cannot occupy the slots needed to close existing rounds.
type Limits struct {
	New, PerOperator, Settlement, SettlementPerOperator int
}

func DefaultLimits() Limits { return Limits{256, 64, 128, 32} }

type admission struct {
	mu               sync.Mutex
	total, max, each int
	active           map[string]int
}

func newAdmission(total, each int) *admission {
	if total < 1 || each < 1 || each > total {
		panic("invalid concurrency budget")
	}
	return &admission{max: total, each: each, active: make(map[string]int)}
}

func (a *admission) enter(operator string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.total >= a.max || a.active[operator] >= a.each {
		return false
	}
	a.total++
	a.active[operator]++
	return true
}

func (a *admission) leave(operator string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.total--
	a.active[operator]--
	if a.active[operator] == 0 {
		delete(a.active, operator)
	}
}
