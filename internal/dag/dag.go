// Package dag validates changes to the task dependency graph before they reach the database.
package dag

import "errors"

var (
	ErrSelfLoop = errors.New("a task cannot depend on itself")
	ErrCycle    = errors.New("dependency would create a cycle")
)

// Edge is a dependency: Child runs only after Parent has completed.
type Edge struct {
	Parent int
	Child  int
}

// ValidateNewEdge reports whether adding next to the existing edges keeps the graph acyclic.
// A cycle appears exactly when Parent is already reachable from Child.
func ValidateNewEdge(existing []Edge, next Edge) error {
	if next.Parent == next.Child {
		return ErrSelfLoop
	}

	children := make(map[int][]int, len(existing))
	for _, e := range existing {
		children[e.Parent] = append(children[e.Parent], e.Child)
	}

	visited := map[int]bool{next.Child: true}
	stack := []int{next.Child}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node == next.Parent {
			return ErrCycle
		}
		for _, c := range children[node] {
			if !visited[c] {
				visited[c] = true
				stack = append(stack, c)
			}
		}
	}
	return nil
}
