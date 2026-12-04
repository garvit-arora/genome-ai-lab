// Package graph implements the deterministic DAG algorithms used by the
// research execution graph. It is pure, dependency-free and fully tested;
// persistence lives in internal/store.
package graph

import (
	"errors"
	"fmt"
	"sort"
)

// Node is one executable task with its prerequisite task IDs.
type Node struct {
	ID   string
	Deps []string
}

// Graph is a validated directed acyclic graph. Iteration order is
// deterministic (insertion order) to keep plans reproducible.
type Graph struct {
	ids      []string
	deps     map[string][]string
	children map[string][]string
	index    map[string]int
}

var ErrDuplicate = errors.New("duplicate node")
var ErrUnknownDep = errors.New("unknown dependency")

// New validates unique IDs and dependency references.
func New(nodes []Node) (*Graph, error) {
	g := &Graph{
		deps:     make(map[string][]string, len(nodes)),
		children: make(map[string][]string, len(nodes)),
		index:    make(map[string]int, len(nodes)),
	}
	for _, n := range nodes {
		if _, ok := g.index[n.ID]; ok {
			return nil, fmt.Errorf("%w: %s", ErrDuplicate, n.ID)
		}
		g.index[n.ID] = len(g.ids)
		g.ids = append(g.ids, n.ID)
		g.deps[n.ID] = append([]string(nil), n.Deps...)
	}
	for _, n := range nodes {
		for _, d := range n.Deps {
			if _, ok := g.index[d]; !ok {
				return nil, fmt.Errorf("%w: %s -> %s", ErrUnknownDep, n.ID, d)
			}
			g.children[d] = append(g.children[d], n.ID)
		}
	}
	return g, nil
}

// Len returns the number of nodes.
func (g *Graph) Len() int { return len(g.ids) }

// Deps returns a copy of the direct prerequisites of id.
func (g *Graph) Deps(id string) []string { return append([]string(nil), g.deps[id]...) }

// Nodes returns node IDs in insertion order.
func (g *Graph) Nodes() []string { return append([]string(nil), g.ids...) }

// Order returns a deterministic topological order. On a cycle it returns
// ErrCycle plus the concrete cycle path for auditing.
func (g *Graph) Order() ([]string, error) {
	indeg := make(map[string]int, len(g.ids))
	for _, id := range g.ids {
		indeg[id] = len(g.deps[id])
	}
	// Kahn's algorithm; a min-heap by insertion index keeps determinism.
	queue := make([]string, 0, len(g.ids))
	for _, id := range g.ids {
		if indeg[id] == 0 {
			queue = append(queue, id)
		}
	}
	sort.SliceStable(queue, func(i, j int) bool { return g.index[queue[i]] < g.index[queue[j]] })
	out := make([]string, 0, len(g.ids))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		out = append(out, id)
		next := make([]string, 0, len(g.children[id]))
		for _, c := range g.children[id] {
			indeg[c]--
			if indeg[c] == 0 {
				next = append(next, c)
			}
		}
		sort.SliceStable(next, func(i, j int) bool { return g.index[next[i]] < g.index[next[j]] })
		queue = append(queue, next...)
	}
	if len(out) != len(g.ids) {
		return nil, &CycleError{Cycle: g.findCycle()}
	}
	return out, nil
}

// CycleError carries the detected cycle (first node repeated at the end is
// omitted).
type CycleError struct{ Cycle []string }

func (e *CycleError) Error() string {
	return fmt.Sprintf("dependency cycle rejected: %v", e.Cycle)
}

// findCycle returns one concrete cycle using iterative DFS colors.
func (g *Graph) findCycle() []string {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(g.ids))
	parent := make(map[string]string, len(g.ids))
	var stackPath []string
	type frame struct {
		id   string
		next int
	}
	var cycle []string
	var dfs func(start string) bool
	dfs = func(start string) bool {
		stack := []frame{{id: start}}
		color[start] = gray
		stackPath = append(stackPath, start)
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			deps := g.deps[f.id]
			if f.next >= len(deps) {
				color[f.id] = black
				stackPath = stackPath[:len(stackPath)-1]
				stack = stack[:len(stack)-1]
				continue
			}
			d := deps[f.next]
			f.next++
			switch color[d] {
			case white:
				color[d] = gray
				parent[d] = f.id
				stack = append(stack, frame{id: d})
				stackPath = append(stackPath, d)
			case gray:
				// Walk parents from f.id back to d.
				var path []string
				cur := f.id
				for cur != d {
					path = append(path, cur)
					p, ok := parent[cur]
					if !ok {
						break
					}
					cur = p
				}
				path = append(path, d)
				// Reverse into traversal order.
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}
				cycle = path
				return true
			}
		}
		return false
	}
	for _, id := range g.ids {
		if color[id] == white && dfs(id) {
			return cycle
		}
	}
	return nil
}

// Ready returns pending nodes whose dependencies are all in done and which are
// not currently active. Order follows insertion order.
func (g *Graph) Ready(done, active map[string]bool) []string {
	out := []string{}
	for _, id := range g.ids {
		if done[id] || active[id] {
			continue
		}
		ok := true
		for _, d := range g.deps[id] {
			if !done[d] {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, id)
		}
	}
	return out
}

// Dependents returns the transitive closure of nodes that depend on id,
// excluding id itself. Used for cache and checkpoint invalidation.
func (g *Graph) Dependents(id string) []string {
	seen := map[string]bool{}
	var walk func(string)
	walk = func(cur string) {
		for _, c := range g.children[cur] {
			if !seen[c] {
				seen[c] = true
				walk(c)
			}
		}
	}
	walk(id)
	out := make([]string, 0, len(seen))
	for _, n := range g.ids {
		if seen[n] {
			out = append(out, n)
		}
	}
	return out
}

// Roots returns nodes without dependencies, in insertion order.
func (g *Graph) Roots() []string {
	out := []string{}
	for _, id := range g.ids {
		if len(g.deps[id]) == 0 {
			out = append(out, id)
		}
	}
	return out
}
