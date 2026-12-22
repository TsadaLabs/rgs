package math

import (
	"slices"
	"testing"
)

func TestWeights(t *testing.T) {
	x := new(Index)
	weights := []uint64{0, 3, 1, 0, 2}
	for i, w := range weights {
		if err := x.Add(w, uint64(i), []byte{byte(i)}); err != nil {
			t.Fatal(err)
		}
	}
	counts := make([]uint64, len(weights))
	for n := range x.Total() {
		i := x.search(n)
		counts[i]++
		payout, events, err := x.At(i)
		if err != nil || len(events) != 1 || int(events[0]) != i || int(payout) != i {
			t.Fatal(i)
		}
	}
	if !slices.Equal(counts, weights) {
		t.Fatal(counts)
	}
	if x.Add(^uint64(0), 0, nil) == nil {
		t.Fatal("overflow")
	}
}

func BenchmarkDraw(b *testing.B) {
	var x Index
	for range 100000 {
		x.Add(1, 100, []byte("[]"))
	}
	b.ReportAllocs()
	for b.Loop() {
		i, err := x.Draw()
		if err != nil {
			b.Fatal(err)
		}
		x.At(i)
	}
}

func TestSharedEvents(t *testing.T) {
	var x Index
	if x.AddReference(1, 0, 0) == nil || x.Total() != 0 {
		t.Fatal("unknown source")
	}
	if x.Add(1, 0, []byte("abc")) != nil || x.Add(1, 2, []byte("defgh")) != nil || x.AddReference(3, 42, 0) != nil || x.Add(1, 3, []byte("i")) != nil {
		t.Fatal("build")
	}
	for i, want := range []string{"abc", "defgh", "abc", "i"} {
		p, b, err := x.At(i)
		if err != nil || string(b) != want || cap(b) != len(b) || i == 2 && p != 42 {
			t.Fatal(i)
		}
	}
	if x.Total() != 6 || x.search(4) != 2 {
		t.Fatal("weight")
	}
}
