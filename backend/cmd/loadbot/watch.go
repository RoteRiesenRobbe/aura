package main

// -watch: bot 0 observes one mob (plan-playtest-versions.md, version B's crowd
// resistance). It locks the mob of that definition id nearest the -orbit /
// -warp centre, moves that centre onto the mob's live position (bots placed
// later ring the mob where it stands, not where it spawned), and records every
// single-snapshot health drop beside the crowd_resist the same snapshot
// carried. At the end it prints, per crowd percent, the hit count, the median
// and mean hit, and their ratios to the 0 % row: the rule says 1 - resist.
// Runbook: devops/loadtest.md "Crowd check (-watch)".
//
// ⚑ A drop is one snapshot's worth of damage: two bots striking in the same
// tick read as one double hit. Drops above 1.5× the group's median are counted
// as such and left out of the median and mean.
// ⚑ Bot 0 is the observer: if its join fails (a reused -name-prefix collides
// on index 0), the run records nothing. Use a fresh prefix every run.

import (
	"flag"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	flatbuffers "github.com/google/flatbuffers/go"

	"github.com/RoteRiesenRobbe/aura/pkg/api/AuraApi"
)

var watchID = flag.Int("watch", 0, "mob definition id (api/mobs \"id\", e.g. 100 = Dragon) for bot 0 to observe: prints crowd_resist and the hit size per crowd percent")

type watcher struct {
	def    uint16
	mu     sync.Mutex
	id     uint64
	lastHP uint32
	maxHP  uint32
	crowd  uint8
	missed int
	hits   map[uint8][]float64 // crowd percent -> health drops
	dead   int
	// the live centre for bots placed later, in world units (float bits)
	cx, cy atomic.Uint64
	locked atomic.Bool
}

var watch *watcher

func initWatch() error {
	if *watchID <= 0 {
		return nil
	}
	if *watchID > math.MaxUint16 {
		return fmt.Errorf("mob id %d out of range", *watchID)
	}
	watch = &watcher{def: uint16(*watchID), hits: map[uint8][]float64{}}
	return nil
}

// centre is where bots are placed: the watched mob once locked, else the flag.
func centre() (float64, float64) {
	if watch != nil && watch.locked.Load() {
		return math.Float64frombits(watch.cx.Load()), math.Float64frombits(watch.cy.Load())
	}
	return warpX, warpY
}

// observe reads one snapshot's mobs (bot 0 only).
func (w *watcher) observe(gs *AuraApi.GameState) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var best *AuraApi.Mob
	bestD := math.MaxFloat64
	cx, cy := centre()
	ent := new(AuraApi.Entity)
	tbl := new(flatbuffers.Table)
	for j := 0; j < gs.EntitiesLength(); j++ {
		if !gs.Entities(ent, j) || ent.EType() != AuraApi.AnyEntityMob || !ent.E(tbl) {
			continue
		}
		m := new(AuraApi.Mob)
		m.Init(tbl.Bytes, tbl.Pos)
		if w.id != 0 {
			if m.Id() == w.id {
				best = m
				break
			}
			continue
		}
		if m.MobId() != w.def {
			continue
		}
		p := m.Pos(nil)
		d := math.Hypot(float64(p.X())/120-cx, float64(p.Y())/120-cy)
		if d < bestD {
			best, bestD = m, d
		}
	}
	if best == nil {
		if w.id == 0 {
			// Not in view: say once what is, so a wrong id or venue reads as such.
			if w.missed++; w.missed == 150 {
				var seen []string
				for j := 0; j < gs.EntitiesLength(); j++ {
					if gs.Entities(ent, j) && ent.EType() == AuraApi.AnyEntityMob && ent.E(tbl) {
						m := new(AuraApi.Mob)
						m.Init(tbl.Bytes, tbl.Pos)
						p := m.Pos(nil)
						seen = append(seen, fmt.Sprintf("mob %d at (%.1f, %.1f)", m.MobId(), float64(p.X())/120, float64(p.Y())/120))
					}
				}
				fmt.Printf("   [watch] no mob %d in view after 5 s; seen: %s\n", w.def, strings.Join(seen, "; "))
			}
			return
		}
		{
			w.missed++
			if w.missed == 90 { // 3 s gone: dead or out of view; relock on the next one
				fmt.Printf("   [watch] #%d gone for 3 s (hp was %d/%d); relocking\n", w.id, w.lastHP, w.maxHP)
				w.id, w.dead = 0, w.dead+1
			}
		}
		return
	}
	w.missed = 0
	p := best.Pos(nil)
	w.cx.Store(math.Float64bits(float64(p.X()) / 120))
	w.cy.Store(math.Float64bits(float64(p.Y()) / 120))
	hp, crowd := best.Health(), best.CrowdResist()
	if w.id == 0 {
		w.id, w.lastHP, w.maxHP, w.crowd = best.Id(), hp, best.MaxHealth(), crowd
		w.locked.Store(true)
		fmt.Printf("   [watch] locked %s #%d L%d at (%.1f, %.1f), hp %d/%d\n",
			"mob "+strconv.Itoa(*watchID), w.id, best.Level(), float64(p.X())/120, float64(p.Y())/120, hp, best.MaxHealth())
		return
	}
	if crowd != w.crowd {
		fmt.Printf("   [watch] crowd_resist %d -> %d (hp %d/%d, bots %d)\n", w.crowd, crowd, hp, w.maxHP, connected.Load())
	}
	// A drop counts only when this snapshot and the one before agree on the
	// percent, so a hit is never filed under a count that changed mid-tick.
	if hp < w.lastHP && crowd == w.crowd {
		w.hits[crowd] = append(w.hits[crowd], float64(w.lastHP-hp))
	}
	w.lastHP, w.crowd = hp, crowd
}

// stepLine is the per-step status: the percent and health now.
func (w *watcher) stepLine() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return fmt.Sprintf("   [watch] #%d crowd_resist %d%%, hp %d/%d", w.id, w.crowd, w.lastHP, w.maxHP)
}

func median(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if len(s) == 0 {
		return 0
	}
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

func mean(xs []float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t / float64(max(len(xs), 1))
}

// report prints the hit table per crowd percent.
func (w *watcher) report() {
	w.mu.Lock()
	defer w.mu.Unlock()
	var keys []int
	for k := range w.hits {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	single := func(xs []float64) (out []float64, doubles int) {
		m := median(xs)
		for _, x := range xs {
			if x > 1.5*m {
				doubles++
			} else {
				out = append(out, x)
			}
		}
		return
	}
	base0, _ := single(w.hits[0])
	b, bm := median(base0), mean(base0)
	fmt.Printf("\nwatch: %s hits per crowd percent (mobs lost %d)\n", "mob "+strconv.Itoa(*watchID), w.dead)
	fmt.Printf("%-8s %-6s %-8s %-8s %-8s %-11s %-11s %-10s\n", "crowd%", "hits", "doubles", "median", "mean", "ratio(med)", "ratio(mean)", "expected")
	for _, k := range keys {
		s, d := single(w.hits[uint8(k)])
		m, mm := median(s), mean(s)
		fmt.Printf("%-8d %-6d %-8d %-8.1f %-8.2f %-11.3f %-11.3f %-10.3f\n", k, len(s), d, m, mm, m/b, mm/bm, 1-float64(k)/100)
	}
}
