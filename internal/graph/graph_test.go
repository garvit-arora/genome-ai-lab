package graph

import (
	"errors"
	"reflect"
	"testing"
)

func TestOrderDeterministic(t *testing.T) {
	g, err := New([]Node{
		{ID: "extract"},
		{ID: "baseline", Deps: []string{"extract"}},
		{ID: "candidate", Deps: []string{"extract"}},
		{ID: "compare", Deps: []string{"baseline", "candidate"}},
		{ID: "verify", Deps: []string{"compare"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	order, err := g.Order()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"extract", "baseline", "candidate", "compare", "verify"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestCycleRejectedWithPath(t *testing.T) {
	g, err := New([]Node{
		{ID: "a", Deps: []string{"c"}},
		{ID: "b", Deps: []string{"a"}},
		{ID: "c", Deps: []string{"b"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Order()
	if err == nil {
		t.Fatal("expected cycle error")
	}
	var ce *CycleError
	if !errors.As(err, &ce) {
		t.Fatalf("want CycleError, got %T", err)
	}
	if len(ce.Cycle) != 3 {
		t.Fatalf("cycle path = %v", ce.Cycle)
	}
}

func TestUnknownDependencyAndDuplicate(t *testing.T) {
	if _, err := New([]Node{{ID: "a", Deps: []string{"missing"}}}); !errors.Is(err, ErrUnknownDep) {
		t.Fatalf("want ErrUnknownDep, got %v", err)
	}
	if _, err := New([]Node{{ID: "a"}, {ID: "a"}}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
}

func TestReadyAndTransitiveDependents(t *testing.T) {
	g, _ := New([]Node{
		{ID: "a"}, {ID: "b", Deps: []string{"a"}}, {ID: "c", Deps: []string{"b"}},
		{ID: "d"}, {ID: "e", Deps: []string{"d"}},
	})
	got := g.Ready(map[string]bool{"a": true}, map[string]bool{"d": true})
	if !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("ready = %v", got)
	}
	got = g.Dependents("a")
	if !reflect.DeepEqual(got, []string{"b", "c"}) {
		t.Fatalf("dependents = %v", got)
	}
	if roots := g.Roots(); !reflect.DeepEqual(roots, []string{"a", "d"}) {
		t.Fatalf("roots = %v", roots)
	}
}

func FuzzOrderNoPanic(f *testing.F) {
	f.Add(uint8(3), uint8(2))
	f.Fuzz(func(t *testing.T, n, deps uint8) {
		count := int(n%8) + 1
		nodes := make([]Node, count)
		for i := 0; i < count; i++ {
			nodes[i] = Node{ID: string(rune('a' + i))}
		}
		for i := 0; i < count; i++ {
			for j := 0; j < int(deps%4); j++ {
				target := (i + j + 1) % count
				nodes[i].Deps = append(nodes[i].Deps, string(rune('a'+target)))
			}
		}
		g, err := New(nodes)
		if err != nil {
			return
		}
		order, err := g.Order()
		if err != nil {
			return
		}
		if len(order) != count {
			t.Fatalf("topological order dropped nodes: %v", order)
		}
	})
}
