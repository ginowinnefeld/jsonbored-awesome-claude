package rules_test

import (
	"slices"
	"testing"

	"example.com/rules"
)

func TestMore(t *testing.T) {
	if got := rules.Names(map[string]int{"b": 1, "a": 2}); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Names = %v", got)
	}
	if low, high := rules.Span(2, 1, 3); low != 1 || high != 3 {
		t.Errorf("Span = %d, %d", low, high)
	}
	if got := rules.Squares(4); !slices.Equal(got, []int{0, 1, 4, 9}) {
		t.Errorf("Squares = %v", got)
	}
}

func TestContextInCleanup(t *testing.T) {
	ctx := t.Context()
	if ctx.Err() != nil {
		t.Error("done too early")
	}
	t.Cleanup(func() {
		if ctx.Err() == nil {
			t.Error("t.Context still works in Cleanup")
		}
	})
}
