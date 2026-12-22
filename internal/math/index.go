// Package math holds an immutable, locally cached outcome table per mode.
package math

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sort"
)

type span struct{ start, end int }

type Index struct {
	cumulative []uint64
	payouts    []uint64
	offsets    []span
	events     []byte
}

func (x *Index) Total() uint64 {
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
	if i < 0 || i >= len(x.offsets) {
		return 0, nil, errors.New("unknown outcome")
	}
	s := x.offsets[i]
	return x.payouts[i], x.events[s.start:s.end:s.end], nil
}
