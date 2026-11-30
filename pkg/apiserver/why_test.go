package apiserver

import (
	"testing"

	"github.com/aenix-io/aeman/pkg/board"
)

// status.why is the root of the plan item tree the card stands in (H16) —
// the one place the board records why the work exists, served so a client
// never re-derives it off the lineage (a review card's lineage is its
// task's chain, and the rule for reading a root off it would be a second
// copy of the rule). A card in no tree carries none: the board cannot say
// why it exists, which is the answer the Strategy board draws as loose work.
func TestACardResourceCarriesItsWhy(t *testing.T) {
	t.Parallel()
	b := hierarchyBoard()
	b.Cards = append(b.Cards,
		board.Card{ItemID: "rv", Title: "review: Invoices", ReviewOf: "t1", Team: "alpha"},
		board.Card{ItemID: "rv-loose", Title: "review: Loose", ReviewOf: "loose", Team: "alpha"},
	)
	find := func(id string) board.Card {
		c, ok := board.Find(b, id)
		if !ok {
			t.Fatalf("%s not on the board", id)
		}
		return c
	}
	// The ROOT answers, not the nearest plan item: the task under the epic
	// and the subtask under the task both stand in the goal's tree.
	for _, id := range []string{"t1", "t1a", "epic", "init", "rv"} {
		why := CardResource(b, find(id)).Status.Why
		if why == nil || why.UID != "goal" || why.Type != board.TypeGoal || why.Title != "Reach Europe" {
			t.Errorf("%s: why = %+v, want the goal root", id, why)
		}
	}
	// A root plan item is its own why.
	if why := CardResource(b, find("goal")).Status.Why; why == nil || why.UID != "goal" {
		t.Errorf("the goal's why = %+v, want itself", why)
	}
	// A card in no tree has none — and a review of one has none either.
	for _, id := range []string{"loose", "loose-sub", "rv-loose"} {
		if why := CardResource(b, find(id)).Status.Why; why != nil {
			t.Errorf("%s: why = %+v, want none", id, why)
		}
	}
}

// The why is also a number beside the person: members[].noWhy counts the
// carried cards that stand in no tree, so "hands full" (carrying against
// wip) and "unjustified work" are one glance at the roster.
func TestMembersCountTheCarriedCardsWithNoWhy(t *testing.T) {
	t.Parallel()
	byLogin := map[string]Member{}
	for _, m := range MembersOf(hierarchyBoard(), nil) {
		byLogin[m.Login] = m
	}
	m, ok := byLogin["dev"]
	if !ok {
		t.Fatal("dev not among the members")
	}
	if m.Carrying != 2 || m.NoWhy != 1 {
		t.Fatalf("dev: %+v — want carrying 2 (the tree task and the loose one), noWhy 1", m)
	}
}
