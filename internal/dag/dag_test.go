package dag

import (
	"errors"
	"testing"
)

func TestValidateNewEdge(t *testing.T) {
	// Coffee workflow: 1 -> 2 -> 4 -> 5, 3 -> 4
	coffee := []Edge{{1, 2}, {2, 4}, {3, 4}, {4, 5}}

	tests := []struct {
		name     string
		existing []Edge
		next     Edge
		want     error
	}{
		{"empty graph", nil, Edge{1, 2}, nil},
		{"self loop", nil, Edge{7, 7}, ErrSelfLoop},
		{"direct back edge", []Edge{{1, 2}}, Edge{2, 1}, ErrCycle},
		{"long back edge", coffee, Edge{5, 1}, ErrCycle},
		{"back edge from a side branch", coffee, Edge{5, 3}, ErrCycle},
		{"parallel branch is fine", coffee, Edge{3, 2}, nil},
		{"duplicate edge is not a cycle", coffee, Edge{1, 2}, nil},
		{"edge to an unknown task", coffee, Edge{5, 42}, nil},
		{"diamond stays acyclic", []Edge{{1, 2}, {1, 3}, {2, 4}}, Edge{3, 4}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateNewEdge(tt.existing, tt.next)
			if !errors.Is(got, tt.want) {
				t.Fatalf("ValidateNewEdge(%v) = %v, want %v", tt.next, got, tt.want)
			}
		})
	}
}
