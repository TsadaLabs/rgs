package load

import (
	"testing"
	"time"
)

func TestNoCatchup(t *testing.T) {
	if n := schedule(time.Now().Add(-time.Second), 100, 10, func(int) bool { t.Fatal("late send"); return true }); n != 10 {
		t.Fatal(n)
	}
	if n := schedule(time.Now(), 1000, 4, func(i int) bool { return false }); n != 4 {
		t.Fatal(n)
	}
}
func TestPercent(t *testing.T) {
	var h histogram
	if h.percent(99) != 0 {
		t.Fatal("empty")
	}
	for i := 1; i <= 100; i++ {
		h.add(time.Duration(i) * time.Millisecond)
	}
	for _, q := range []int64{50, 95, 99} {
		n := h.percent(q)
		if n < float64(q) || n > float64(q)*1.02 {
			t.Fatal(q, n)
		}
	}
}
func TestProfile(t *testing.T) {
	p, err := configure("baseline", 2000, 2)
	if err != nil || p.Players != 10000 || p.Seconds != 1800 || p.Rows*p.Games != 10000000 {
		t.Fatal(p, err)
	}
	for _, v := range []int{0, 3, -1} {
		if _, err = configure("smoke", 100, v); err == nil {
			t.Fatal(v)
		}
	}
}

func TestPendingRetrySurvivesAdmissionRefusal(t *testing.T) {
	if retry(503, false, 0) || !retry(202, false, 0) || !retry(503, false, 1) || !retry(503, true, 0) || retry(409, true, 1) {
		t.Fatal("unsafe retry policy")
	}
}
