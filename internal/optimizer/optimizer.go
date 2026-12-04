// Package optimizer implements bounded, explainable optimisation routines:
// exact 0/1 knapsack for small additive contexts, Pareto frontier reduction,
// and dependency-aware priority heuristics. It never claims global optimality
// outside the documented DP preconditions.
package optimizer

import (
	"errors"
	"fmt"
	"sort"
)

// Item is a selectable candidate with an integer cost and a non-negative value.
type Item struct {
	ID    string
	Cost  int64
	Value float64
}

// Selection is the exact DP result for a single additive resource.
type Selection struct {
	ItemIDs []string
	Cost    int64
	Value   float64
	Method  string
}

var ErrNegativeCost = errors.New("negative cost")

// Knapsack solves 0/1 knapsack exactly in O(n*B) for small discretised budgets.
// Preconditions: costs are integral, non-negative and the budget is bounded.
// It refuses instances that would imply a state explosion instead of silently
// approximating.
func Knapsack(items []Item, budget int64) (Selection, error) {
	const maxStates = 20_000_000
	if budget < 0 {
		return Selection{}, fmt.Errorf("budget must be non-negative")
	}
	for _, it := range items {
		if it.Cost < 0 {
			return Selection{}, fmt.Errorf("%w: item %s", ErrNegativeCost, it.ID)
		}
	}
	if int64(len(items))*(budget+1) > maxStates {
		return Selection{}, fmt.Errorf("knapsack instance too large: %d items x %d budget units", len(items), budget)
	}
	n := len(items)
	b := int(budget)
	dp := make([]float64, b+1)
	// keep[i][w] records whether item i-1 was taken for weight w.
	keep := make([][]bool, n)
	for i := range keep {
		keep[i] = make([]bool, b+1)
	}
	for i := 0; i < n; i++ {
		it := items[i]
		c := int(it.Cost)
		for w := b; w >= c; w-- {
			cand := dp[w-c] + it.Value
			if cand > dp[w]+1e-12 {
				dp[w] = cand
				keep[i][w] = true
			}
		}
	}
	chosen := make([]string, 0, n)
	w := b
	for i := n - 1; i >= 0; i-- {
		if keep[i][w] {
			chosen = append(chosen, items[i].ID)
			w -= int(items[i].Cost)
		}
	}
	for i, j := 0, len(chosen)-1; i < j; i, j = i+1, j-1 {
		chosen[i], chosen[j] = chosen[j], chosen[i]
	}
	var cost int64
	for _, id := range chosen {
		for _, it := range items {
			if it.ID == id {
				cost += it.Cost
			}
		}
	}
	return Selection{ItemIDs: chosen, Cost: cost, Value: dp[b], Method: "exact-dp-o(nB)"}, nil
}

// BruteForce is a test oracle for small instances; it is intentionally not used
// in production paths.
func BruteForce(items []Item, budget int64) Selection {
	best := Selection{Method: "brute-force-oracle"}
	n := len(items)
	if n > 20 {
		panic("brute force limited to 20 items")
	}
	for mask := 0; mask < 1<<n; mask++ {
		var cost int64
		var value float64
		ids := []string{}
		ok := true
		for i := 0; i < n; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			cost += items[i].Cost
			if cost > budget {
				ok = false
				break
			}
			value += items[i].Value
			ids = append(ids, items[i].ID)
		}
		if ok && value > best.Value+1e-12 {
			best = Selection{ItemIDs: ids, Cost: cost, Value: value, Method: "brute-force-oracle"}
		}
	}
	return best
}

// Point is a multi-objective candidate: lower cost and higher value are better.
type Point struct {
	ID    string
	Cost  float64
	Value float64
}

// Pareto returns the non-dominated frontier sorted by ascending cost.
// Ties on both dimensions are deduplicated deterministically.
func Pareto(points []Point) []Point {
	sorted := append([]Point(nil), points...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Cost != sorted[j].Cost {
			return sorted[i].Cost < sorted[j].Cost
		}
		if sorted[i].Value != sorted[j].Value {
			return sorted[i].Value > sorted[j].Value
		}
		return sorted[i].ID < sorted[j].ID
	})
	frontier := []Point{}
	bestValue := -1e308
	for _, p := range sorted {
		// With ascending cost, a point is dominated if an earlier cheaper point
		// has value >= it. Equal points are kept once via ID ordering.
		if p.Value > bestValue+1e-12 {
			if len(frontier) > 0 && frontier[len(frontier)-1].Value == p.Value {
				continue
			}
			frontier = append(frontier, p)
			bestValue = p.Value
		}
	}
	return frontier
}

// Task is a schedulable unit for the dependency-aware greedy heuristic.
type Task struct {
	ID       string
	Priority int
	Cost     int64
	Deps     []string
}

// GreedySchedule returns a deterministic dependency-respecting order under a
// hard cost cap, selecting highest priority per unit cost first. It is a
// baseline, not an optimality claim; compare with CP-SAT before trusting it.
func GreedySchedule(tasks []Task, budget int64) ([]string, int64, error) {
	byID := make(map[string]Task, len(tasks))
	for _, t := range tasks {
		if _, ok := byID[t.ID]; ok {
			return nil, 0, fmt.Errorf("duplicate task %s", t.ID)
		}
		if t.Cost < 0 {
			return nil, 0, ErrNegativeCost
		}
		byID[t.ID] = t
	}
	done := make(map[string]bool, len(tasks))
	order := []string{}
	var spent int64
	for len(done) < len(tasks) {
		ready := []Task{}
		for _, t := range tasks {
			if done[t.ID] {
				continue
			}
			ok := true
			for _, d := range t.Deps {
				if _, exists := byID[d]; !exists {
					return nil, 0, fmt.Errorf("task %s depends on unknown %s", t.ID, d)
				}
				if !done[d] {
					ok = false
					break
				}
			}
			if ok {
				ready = append(ready, t)
			}
		}
		if len(ready) == 0 {
			return nil, 0, fmt.Errorf("cycle or unsatisfiable dependencies")
		}
		sort.SliceStable(ready, func(i, j int) bool {
			// Higher priority density first, then higher priority, then ID.
			di := float64(ready[i].Priority) / float64(max64(ready[i].Cost, 1))
			dj := float64(ready[j].Priority) / float64(max64(ready[j].Cost, 1))
			if di != dj {
				return di > dj
			}
			if ready[i].Priority != ready[j].Priority {
				return ready[i].Priority > ready[j].Priority
			}
			return ready[i].ID < ready[j].ID
		})
		t := ready[0]
		if spent+t.Cost > budget {
			return order, spent, fmt.Errorf("budget exhausted before task %s", t.ID)
		}
		done[t.ID] = true
		order = append(order, t.ID)
		spent += t.Cost
	}
	return order, spent, nil
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
