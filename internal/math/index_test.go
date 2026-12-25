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

func TestProduct(t *testing.T) {
	var a, b Index
	a.Add(2, 0, []byte("[ ]"))
	a.Add(1, 40, []byte("[1,2]"))
	b.Add(0, 20, []byte("[3]"))
	b.Add(3, 10, []byte("[4]"))
	b.Add(1, 0, []byte("[]"))
	x, err := Product(a, b)
	if err != nil || x.Total() != 12 {
		t.Fatal(err)
	}
	counts := make([]int, 6)
	for i := range x.Total() {
		counts[x.search(i)]++
	}
	if !slices.Equal(counts, []int{0, 6, 2, 0, 3, 1}) {
		t.Fatal(counts)
	}
	for i, want := range []string{"[3]", "[4]", "[]", "[1,2,3]", "[1,2,4]", "[1,2]"} {
		pay, data, err := x.At(i)
		if err != nil || pay != []uint64{20, 10, 0, 60, 50, 40}[i] || string(data) != want {
			t.Fatal(i, pay, string(data))
		}
	}
	for _, i := range []int{-1, 6} {
		if _, _, err := x.At(i); err == nil {
			t.Fatal(i)
		}
	}
	var huge Index
	huge.Add(^uint64(0), 0, nil)
	if _, err := Product(a, huge); err == nil {
		t.Fatal("ticket overflow")
	}
	if _, err := Product(a, x); err == nil {
		t.Fatal("nested product")
	}
}
