package runbook

import (
	"sort"

	"cpm-float/internal/network"
)

func (b *Book) AverageDuration() (float64, int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	sum := 0.0
	n := 0
	for _, e := range b.items {
		sum += e.Duration
		n++
	}
	if n == 0 {
		return 0, 0
	}
	return sum / float64(n), n
}

func (b *Book) LongestProject() (float64, string) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	best := 0.0
	id := ""
	for _, e := range b.items {
		if e.Duration > best {
			best = e.Duration
			id = e.ID
		}
	}
	return best, id
}

func (b *Book) CriticalActivityCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for _, e := range b.items {
		for _, a := range e.Activities {
			if a.Critical {
				n++
			}
		}
	}
	return n
}

func (b *Book) Similar(target network.Input, tol float64) []Entry {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Entry, 0)
	for _, e := range b.items {
		if len(e.Input.Activities) != len(target.Activities) {
			continue
		}
		if durationsMatch(e.Input, target, tol) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Seq < out[j].Seq
	})
	return out
}

func (b *Book) HasCriticalPath() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for _, e := range b.items {
		if len(e.CriticalPath) > 0 {
			n++
		}
	}
	return n
}

func durationsMatch(a, b network.Input, tol float64) bool {
	byID := make(map[string]float64)
	for _, act := range b.Activities {
		byID[act.ID] = act.Duration
	}
	for _, act := range a.Activities {
		v, ok := byID[act.ID]
		if !ok {
			return false
		}
		d := act.Duration - v
		if d < 0 {
			d = -d
		}
		if v > 0 && d/v > tol {
			return false
		}
	}
	return true
}
