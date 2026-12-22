//go:build integration && linux

package load

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/internal/rounds"
)

const play = "/wallet/play"
const end = "/wallet/end-round"
const event = "/bet/event"
const balance = "/wallet/balance"

type response struct {
	Round   rounds.Round
	Balance rounds.Balance
	Event   string
}

func (r *rig) send(a *player, replica int, path, key string, id int64) (response, int) {
	body := map[string]any{"sessionID": a.token}
	if path == play {
		body["amount"] = 1000000
		body["mode"] = "BASE"
	}
	if path == event {
		body["event"] = "step"
	}
	b, _ := json.Marshal(body)
	app := r.api[(replica+replica/r.p.Tenants)%len(r.api)]
	req, _ := http.NewRequest(http.MethodPost, app.url+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", a.origin)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if id != 0 {
		req.Header.Set("X-Bet-ID", strconv.FormatInt(id, 10))
	}
	start := time.Now()
	res, err := app.http.Do(req)
	var result response
	code := 0
	if err == nil {
		raw, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		code = res.StatusCode
		if readErr != nil || code == 200 && (json.Unmarshal(raw, &result) != nil || path != event && result.Balance.Currency != "USD" || path == play && result.Round.ID <= 0 || path == event && result.Event != "step") {
			code = -1
		}
	} else if os.IsTimeout(err) {
		code = -2
	}
	elapsed := time.Since(start)
	r.metrics.inc("http")
	r.metrics.inc(path + " " + strconv.Itoa(code))
	r.metrics.inc(a.operator + " HTTP")
	if code == 200 {
		if a.operator != "tenant0" {
			r.metrics.record("peers"+path, elapsed)
		}
		r.metrics.record("full"+path, elapsed)
		r.metrics.record(a.operator+path, elapsed)
	} else if code != 202 {
		r.metrics.inc("errors")
		r.metrics.inc(a.operator + " errors")
	}
	return result, code
}

func (r *rig) command(a *player, i int, path, key string, id int64) (response, bool) {
	start := time.Now()
	for attempt := range 13 {
		result, code := r.send(a, i+attempt, path, key, id)
		if code == 200 {
			r.metrics.record("command"+path, time.Since(start))
			return result, true
		}
		if !retry(code, path == end, attempt) {
			break
		}
		time.Sleep(time.Second)
	}
	return response{}, false
}

func (r *rig) round(a *player, i int, credits chan struct{}, start time.Time) {
	key := "play-" + strconv.Itoa(i)
	v, ok := r.command(a, i, play, key, 0)
	if !ok {
		return
	}
	r.metrics.inc("accepted")
	if time.Since(start) < time.Duration(r.p.Seconds)*time.Second {
		r.metrics.inc("acceptedInWindow")
	}
	if n := r.p.DuplicateEvery; n > 0 && i%n == 0 {
		other, ok := r.command(a, i+1, play, key, 0)
		if !ok || other.Round.ID != v.Round.ID || !bytes.Equal(other.Round.State, v.Round.State) || other.Round.Payout != v.Round.Payout {
			r.metrics.inc("duplicateMismatch")
		}
	}
	if v.Round.Active {
		select {
		case <-credits:
			r.send(a, i, event, "", v.Round.ID)
		default:
		}
		if _, ok = r.command(a, i+1, end, "end-"+strconv.Itoa(i), v.Round.ID); !ok {
			return
		}
	}
	r.metrics.inc("completed")
	if time.Since(start) < time.Duration(r.p.Seconds)*time.Second {
		r.metrics.inc("completedInWindow")
	}
}

type sample struct {
	AtMS                    int64
	Accepted, Completed     int
	Pending, Due, LockWaits int
	LagMS                   float64
}
type resources struct {
	WAL, Storage, RSSKiB, CPUus int64
	GC                          uint32
	PauseNS                     uint64
}

func (r *rig) resources(t *testing.T) resources {
	q := usage(t)
	check(t, r.db.QueryRow(t.Context(), `SELECT pg_wal_lsn_diff(pg_current_wal_insert_lsn(),'0/0')::bigint,
 sum(pg_total_relation_size(oid))::bigint FROM pg_class
 WHERE relnamespace='public'::regnamespace AND relname IN ('rounds','commands','books','wallet_operations','delivery_attempts')`).Scan(&q.WAL, &q.Storage))
	return q
}
func delta(a, b resources) resources {
	return resources{a.WAL - b.WAL, a.Storage - b.Storage, a.RSSKiB, a.CPUus - b.CPUus, a.GC - b.GC, a.PauseNS - b.PauseNS}
}
func usage(t *testing.T) resources {
	var q resources
	var u syscall.Rusage
	check(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	q.CPUus = (u.Utime.Nano() + u.Stime.Nano()) / 1000
	q.RSSKiB = u.Maxrss
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	q.GC, q.PauseNS = m.NumGC, m.PauseTotalNs
	return q
}

func (r *rig) sample(t *testing.T, start time.Time) sample {
	var s sample
	check(t, r.db.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER(WHERE due<=now()),coalesce(greatest(0,extract(epoch FROM now()-min(due))*1000),0)::float8,
 (SELECT count(*) FROM pg_stat_activity WHERE wait_event_type='Lock') FROM wallet_operations WHERE status='pending'`).Scan(&s.Pending, &s.Due, &s.LagMS, &s.LockWaits))
	s.AtMS = time.Since(start).Milliseconds()
	r.metrics.mu.Lock()
	s.Accepted = r.metrics.counts["accepted"]
	s.Completed = r.metrics.counts["completed"]
	r.metrics.mu.Unlock()
	return s
}

type journal struct{ Rounds, Closed, Bets, Wins, Mismatch, Unfinished, Invalid int }

func (r *rig) verify(t *testing.T) journal {
	var j journal
	check(t, r.db.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER (WHERE status='CLOSED'),
 count(*) FILTER (WHERE NOT EXISTS(SELECT FROM wallet_operations o WHERE o.round_id=r.id AND o.action='bet' AND o.units=r.debit AND o.status='applied')
 OR (payout>0) IS DISTINCT FROM EXISTS(SELECT FROM wallet_operations o WHERE o.round_id=r.id AND o.action='win' AND o.units=r.payout AND o.status='applied')
 OR NOT EXISTS(SELECT FROM books WHERE hash=r.book_hash AND sha256(payload)=hash))
 FROM rounds r`).Scan(&j.Rounds, &j.Closed, &j.Invalid))
	check(t, r.db.QueryRow(t.Context(), `SELECT count(*) FILTER(WHERE e.action='bet'), count(*) FILTER(WHERE e.action='win'),
 count(*) FILTER(WHERE o.id IS NULL OR e.transaction_id IS NULL OR e.action<>o.action OR e.round_id<>o.round_id::text OR e.tenant<>r.operator OR e.player_id<>r.player OR o.receipt IS DISTINCT FROM e.receipt OR o.status<>'applied' OR e.after_units-e.before_units<>CASE o.action WHEN 'bet' THEN -o.units ELSE o.units END),
 (SELECT count(*) FROM commands WHERE http_status IS DISTINCT FROM 200)
 FROM wallet_operations o JOIN rounds r ON r.id=o.round_id FULL JOIN load_entries e ON e.transaction_id=o.id`).Scan(&j.Bets, &j.Wins, &j.Mismatch, &j.Unfinished))
	return j
}

type report struct {
	API                                                                              []resources
	Worker                                                                           resources
	Started                                                                          time.Time
	Go, Arch, Postgres                                                               string
	Profile                                                                          profile
	SetupMS, ElapsedMS, Missed, MissedBalances, MissedEvents, Dropped, BytesPerRound int64
	Latency                                                                          map[string]summary
	Counts                                                                           map[string]int
	Queue                                                                            []sample
	Resources                                                                        resources
	Journal                                                                          journal
	Violations                                                                       []string
}

func TestProfileRun(t *testing.T) {
	if os.Getenv("RGS_LOAD") != "isolated" {
		t.Skip("requires isolated Compose stack")
	}
	rate, err := strconv.Atoi(os.Getenv("RATE"))
	check(t, err)
	replicas, err := strconv.Atoi(os.Getenv("REPLICAS"))
	check(t, err)
	p, err := configure(os.Getenv("PROFILE"), rate, replicas)
	check(t, err)
	out := report{Profile: p, Go: runtime.Version(), Arch: runtime.GOARCH}
	boot := time.Now()
	r := newRig(t, p)
	check(t, r.db.QueryRow(t.Context(), "SHOW server_version").Scan(&out.Postgres))
	if p.Warm {
		for i := range max(p.Tenants, p.Replicas) {
			if _, code := r.send(&r.players[i], i, balance, "", 0); code != 200 {
				t.Fatal("warmup", code)
			}
		}
	}
	out.SetupMS = time.Since(boot).Milliseconds()
	r.metrics.mu.Lock()
	r.metrics.times = map[string]*histogram{}
	r.metrics.counts = map[string]int{}
	r.metrics.mu.Unlock()
	for _, c := range r.api {
		c.start(t)
	}
	r.worker.start(t)
	before := r.resources(t)
	start := time.Now().Add(25 * time.Millisecond)
	out.Started = start.UTC()
	r.lag.Store(p.SlowMS != 0)
	var schedulers, inflight sync.WaitGroup
	var missed atomic.Int64
	credits := make(chan struct{}, max(1, p.Rate/10))
	schedulers.Go(func() {
		missed.Store(int64(schedule(start, p.Rate, p.Seconds*p.Rate, func(i int) bool {
			a := &r.players[i%len(r.players)]
			if !a.busy.CompareAndSwap(false, true) {
				return false
			}
			inflight.Go(func() { defer a.busy.Store(false); r.round(a, i, credits, start) })
			return true
		})))
	})
	schedulers.Go(func() {
		limit := make(chan struct{}, max(10, p.Rate/5))
		out.MissedBalances = int64(schedule(start, max(1, p.Rate/20), p.Seconds*max(1, p.Rate/20), func(i int) bool {
			select {
			case limit <- struct{}{}:
				inflight.Go(func() { defer func() { <-limit }(); r.send(&r.players[(i+1)%len(r.players)], i, balance, "", 0) })
				return true
			default:
				return false
			}
		}))
	})
	schedulers.Go(func() {
		out.MissedEvents = int64(schedule(start, p.Rate/10, p.Seconds*(p.Rate/10), func(i int) bool {
			select {
			case credits <- struct{}{}:
				return true
			default:
				return false
			}
		}))
	})
	done := make(chan struct{})
	go func() {
		schedulers.Wait()
		r.lag.Store(false)
		inflight.Wait()
		close(done)
	}()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
loop:
	for {
		select {
		case <-tick.C:
			out.Queue = append(out.Queue, r.sample(t, start))
		case <-done:
			break loop
		}
	}
	out.ElapsedMS = time.Since(start).Milliseconds()
	out.Queue = append(out.Queue, r.sample(t, start))
	out.MissedEvents += int64(len(credits))
	out.Missed = missed.Load()
	out.Dropped = r.dropped.Load()
	after := r.resources(t)
	out.Resources = delta(after, before)
	for _, c := range r.api {
		out.API = append(out.API, c.stop(t, r.metrics))
	}
	out.Worker = r.worker.stop(t, r.metrics)
	out.Latency, out.Counts = r.metrics.report()
	j := r.verify(t)
	out.Journal = j
	if j.Closed > 0 {
		out.BytesPerRound = out.Resources.Storage / int64(j.Closed)
	}
	valid := j.Rounds > 0 && j.Rounds == j.Closed && j.Bets == j.Rounds && j.Mismatch+j.Unfinished+j.Invalid+out.Counts["duplicateMismatch"] == 0 && j.Bets == out.Counts["accepted"] && j.Closed == out.Counts["completed"]
	if !valid {
		out.Violations = append(out.Violations, "journal")
	}
	for _, path := range []string{play, end} {
		a, b := out.Latency["internal"+path], out.Latency["full"+path]
		if a.N == 0 || b.N == 0 || a.P95ms > 10 || a.P99ms > 25 || b.P99ms > 100 {
			out.Violations = append(out.Violations, path)
		}
	}
	if out.Missed+out.MissedBalances+out.MissedEvents > 0 || out.Counts["errors"] > 0 || j.Bets != p.Rate*p.Seconds {
		out.Violations = append(out.Violations, "throughput")
	}
	if len(out.Queue) > 10 && out.Queue[len(out.Queue)-2].Due > out.Queue[0].Due {
		out.Violations = append(out.Violations, "backlog")
	}
	if out.Queue[len(out.Queue)-1].Pending != 0 {
		out.Violations = append(out.Violations, "queue")
	}
	data, err := json.Marshal(out)
	check(t, err)
	fmt.Println("RGS_REPORT", string(data))
	if (p.Name == "baseline" || p.Name == "soak") && len(out.Violations) > 0 {
		t.Fatal("qualification targets missed")
	}
	if !valid || p.Name == "smoke" && (out.Counts["errors"] != 0 || j.Bets+int(out.Missed) != p.Rate*p.Seconds || out.Missed > 0) || p.Name == "fault" && out.Dropped == 0 {
		t.Fatal("incomplete run or reconciliation failed")
	}
}
