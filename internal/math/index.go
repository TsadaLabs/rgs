// Package math holds an immutable, locally cached outcome table per mode.
package math

import (
	"bytes"
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"sort"
)

type span struct{ start, end int }

type Index struct {
	// A product keeps both axes compact. It never stores the Cartesian grid.
	axes       *[2]Index
	cumulative []uint64
	payouts    []uint64
	offsets    []span
	events     []byte
}

// Product combines two validated event-array tables. Position is persisted as
// a signed 32-bit database integer. The caller must freeze the inputs.
func Product(a, b Index) (Index, error) {
	if a.axes != nil || b.axes != nil || a.Total() == 0 || b.Total() == 0 ||
		a.Total() > math.MaxUint64/b.Total() || len(a.offsets) > math.MaxInt32/len(b.offsets) {
		return Index{}, errors.New("invalid product size")
	}
	return Index{axes: &[2]Index{a, b}}, nil
}

func (x *Index) Total() uint64 {
	if x.axes != nil {
		return x.axes[0].Total() * x.axes[1].Total()
	}
	if len(x.cumulative) == 0 {
		return 0
	}
	return x.cumulative[len(x.cumulative)-1]
}

func (x *Index) Add(weight, payout uint64, events []byte) error {
	s := span{len(x.events), len(x.events) + len(events)}
	if err := x.add(weight, payout, s); err != nil {
		return err
	}
	x.events = append(x.events, events...)
	return nil
}

// AddReference shares an existing immutable event sequence across outcomes.
func (x *Index) AddReference(weight, payout uint64, source int) error {
	if source < 0 || source >= len(x.offsets) {
		return errors.New("unknown source outcome")
	}
	return x.add(weight, payout, x.offsets[source])
}
func (x *Index) add(weight, payout uint64, s span) error {
	if x.axes != nil {
		return errors.New("immutable product")
	}
	total := x.Total() + weight
	if total < weight {
		return errors.New("weight overflow")
	}
	x.cumulative = append(x.cumulative, total)
	x.payouts = append(x.payouts, payout)
	x.offsets = append(x.offsets, s)
	return nil
}

func (x *Index) search(ticket uint64) int {
	if x.axes != nil {
		a, b := &x.axes[0], &x.axes[1]
		return a.search(ticket/b.Total())*len(b.offsets) + b.search(ticket%b.Total())
	}
	return sort.Search(len(x.cumulative), func(i int) bool { return x.cumulative[i] > ticket })
}

func (x *Index) Draw() (int, error) {
	if x.Total() == 0 {
		return 0, errors.New("empty distribution")
	}
	n, err := rand.Int(rand.Reader, new(big.Int).SetUint64(x.Total()))
	if err != nil {
		return 0, err
	}
	return x.search(n.Uint64()), nil
}

// At returns a read-only view over a single record.
func (x *Index) At(i int) (uint64, []byte, error) {
	if x.axes != nil {
		width := len(x.axes[1].offsets)
		a, left, err := x.axes[0].At(i / width)
		if err != nil {
			return 0, nil, err
		}
		b, right, err := x.axes[1].At(i % width)
		if err != nil {
			return 0, nil, err
		}
		if a > math.MaxUint64-b || len(left) < 2 || len(right) < 2 {
			return 0, nil, errors.New("invalid outcome pair")
		}
		l, r := bytes.TrimSpace(left[1:len(left)-1]), bytes.TrimSpace(right[1:len(right)-1])
		if len(l) == 0 {
			return a + b, right, nil
		}
		if len(r) == 0 {
			return a + b, left, nil
		}
		state := make([]byte, 0, len(l)+len(r)+3)
		state = append(state, '[')
		state = append(state, l...)
		state = append(state, ',')
		state = append(state, r...)
		return a + b, append(state, ']'), nil
	}
	if i < 0 || i >= len(x.offsets) {
		return 0, nil, errors.New("unknown outcome")
	}
	s := x.offsets[i]
	return x.payouts[i], x.events[s.start:s.end:s.end], nil
}
