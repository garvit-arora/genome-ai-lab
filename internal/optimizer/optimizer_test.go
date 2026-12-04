package optimizer

import (
	"math/rand/v2"
	"testing"
)

func TestKnapsackMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 7))
	for trial := 0; trial < 300; trial++ {
		n := 1 + rng.IntN(9)
		items := make([]Item, n)
		for i := range items {
			items[i] = Item{
				ID:    string(rune('a' + i)),
				Cost:  int64(rng.IntN(12)),
				Value: float64(rng.IntN(100)) / 10,
			}
		}
		budget := int64(rng.IntN(40))
		got, err := Knapsack(items, budget)
		if err != nil {
			t.Fatal(err)
		}
		want := BruteForce(items, budget)
		if got.Cost > budget {
			t.Fatalf("over budget: %d > %d", got.Cost, budget)
		}
		if diff := got.Value - want.Value; diff > 1e-9 || diff < -1e-9 {
			t.Fatalf("trial %d: dp value %f != brute %f (items %+v budget %d)", trial, got.Value, want.Value, items, budget)
		}
	}
}

func TestKnapsackRejectsBadInput(t *testing.T) {
	if _, err := Knapsack([]Item{{ID: "x", Cost: -1}}, 10); err == nil {
		t.Fatal("expected negative cost rejection")
	}
	if _, err := Knapsack([]Item{{ID: "x", Cost: 1}}, -1); err == nil {
		t.Fatal("expected negative budget rejection")
	}
}

func TestParetoFrontier(t *testing.T) {
	got := Pareto([]Point{
		{ID: "a", Cost: 1, Value: 3},
		{ID: "b", Cost: 2, Value: 4},
		{ID: "c", Cost: 2, Value: 3.5},
		{ID: "d", Cost: 3, Value: 5},
		{ID: "e", Cost: 4, Value: 4},
	})
	wantIDs := []string{"a", "b", "d"}
	if len(got) != len(wantIDs) {
		t.Fatalf("frontier = %+v", got)
	}
	for i := range wantIDs {
		if got[i].ID != wantIDs[i] {
			t.Fatalf("frontier = %+v", got)
		}
	}
}

func TestGreedyDependencyOrder(t *testing.T) {
	order, cost, err := GreedySchedule([]Task{
		{ID: "a", Priority: 5, Cost: 2},
		{ID: "b", Priority: 9, Cost: 3, Deps: []string{"a"}},
		{ID: "c", Priority: 4, Cost: 1},
	}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 3 || order[0] != "c" {
		t.Fatalf("order = %v", order)
	}
	if cost != 6 {
		t.Fatalf("cost = %d", cost)
	}
	if _, _, err := GreedySchedule([]Task{
		{ID: "x", Cost: 5, Deps: []string{"y"}},
		{ID: "y", Cost: 1, Deps: []string{"x"}},
	}, 10); err == nil {
		t.Fatal("expected cycle rejection")
	}
	if _, _, err := GreedySchedule([]Task{{ID: "x", Cost: 9}, {ID: "y", Cost: 9}}, 10); err == nil {
		t.Fatal("expected budget error")
	}
}
