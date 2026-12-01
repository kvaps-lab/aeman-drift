package board

import (
	"slices"
	"testing"
)

func TestCarryingNowCountsAcrossEveryTeam(t *testing.T) {
	t.Parallel()
	today := "2026-09-02"

	b := Board{Cards: []Card{
		// The same person, in two teams: the number is theirs, not a team's.
		{ItemID: "a", Assignees: []string{"kvaps"}, Team: "portal"},
		{ItemID: "b", Assignees: []string{"kvaps"}, Team: "features"},
		// Somebody else's.
		{ItemID: "c", Assignees: []string{"lexfrei"}, Team: "portal"},
		// Nobody's: a card waiting for an owner counts against no one.
		{ItemID: "d", Team: "portal"},
	}}
	got := CarryingNow(b, today)
	if got["kvaps"] != 2 || got["lexfrei"] != 1 {
		t.Fatalf("CarryingNow = %v, want kvaps 2 and lexfrei 1", got)
	}
	if len(got) != 2 {
		t.Fatalf("CarryingNow = %v, want nobody else in it", got)
	}
}

func TestCarryingNowLeavesOutWhatIsNotBeingCarried(t *testing.T) {
	t.Parallel()
	today := "2026-09-02"

	for _, tc := range []struct {
		name string
		card Card
	}{
		{"work already finished", Card{Stage: StageDone}},
		{"work at a hundred percent", Card{Progress: 100}},
		{"a card parked in its team's backlog", Card{Parked: true}},
		{"a subtask, which rides its parent", Card{Parent: "p1"}},
		{"the board's own bookkeeping", Card{Title: SprintStateTitle}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := tc.card
			c.ItemID, c.Assignees = "x", []string{"kvaps"}
			if got := CarryingNow(Board{Cards: []Card{c}}, today); len(got) != 0 {
				t.Fatalf("CarryingNow = %v, want nothing", got)
			}
		})
	}
}

// NoWhyNow is CarryingNow asked the why question (H16): of the cards a
// person is carrying right now, how many stand in no plan item tree — the
// work the board cannot say why it exists. It counts exactly the carried
// set, so the number reads beside carrying and wip as one glance: hands
// full, and how much of it answers nothing.
func TestNoWhyNowCountsTheCarriedCardsWithNoWhy(t *testing.T) {
	t.Parallel()
	today := "2026-09-02"

	b := Board{Cards: []Card{
		// A task in a tree: carried, and its why is the goal.
		{ItemID: "goal", Title: "Reach Europe", Type: TypeGoal},
		{ItemID: "t1", Title: "Invoices", Parent: "goal", Assignees: []string{"kvaps"}, SprintStart: today},
		// Loose work: carried, and the board cannot say why it exists.
		{ItemID: "t2", Title: "Fix build", Assignees: []string{"kvaps"}, SprintStart: today},
		{ItemID: "t3", Title: "Spike", Assignees: []string{"kvaps"}},
		// Not carried, so not counted either: parked, finished, nobody's.
		{ItemID: "t4", Title: "Parked", Assignees: []string{"kvaps"}, Parked: true},
		{ItemID: "t5", Title: "Done", Assignees: []string{"kvaps"}, Progress: 100},
		{ItemID: "t6", Title: "Nobody's"},
		// A review rides its task's why: reviewing tree work answers,
		// reviewing loose work does not.
		{ItemID: "rv1", Title: "review: Invoices", ReviewOf: "t1", Assignees: []string{"lexfrei"}},
		{ItemID: "rv2", Title: "review: Fix build", ReviewOf: "t2", Assignees: []string{"lexfrei"}},
	}}
	got := NoWhyNow(b, today)
	if got["kvaps"] != 2 {
		t.Errorf("NoWhyNow[kvaps] = %d, want 2 (the loose task and the spike)", got["kvaps"])
	}
	if got["lexfrei"] != 1 {
		t.Errorf("NoWhyNow[lexfrei] = %d, want 1 (the review of loose work)", got["lexfrei"])
	}
	if len(got) != 2 {
		t.Errorf("NoWhyNow = %v, want nobody else in it", got)
	}
}

func TestCarryingNowCountsWorkOwedAndWorkOfToday(t *testing.T) {
	t.Parallel()
	today := "2026-09-02"
	b := Board{Cards: []Card{
		// Owed on a day gone by: still theirs, and still not done.
		{ItemID: "a", Assignees: []string{"kvaps"}, StartDate: "2026-08-17", Day: "2026-08-21"},
		// Today's own.
		{ItemID: "b", Assignees: []string{"kvaps"}, StartDate: today, Day: today},
		// Under way.
		{ItemID: "c", Assignees: []string{"kvaps"}, Progress: 40},
	}}
	if got := CarryingNow(b, today); got["kvaps"] != 3 {
		t.Fatalf("CarryingNow = %v, want 3", got)
	}
}

// FinishFirst is the wip limit's other half: the limit refuses new work
// while the hands are full, and this is the order that empties them — the
// carried cards, lightest first, ties keeping the board's own order.
func TestFinishFirstEmptiesTheHandsLightestFirst(t *testing.T) {
	t.Parallel()
	today := "2026-09-02"

	b := Board{Cards: []Card{
		// In board order: the L stands first, the two M's after it, the S
		// last — the finish-first order reverses the weights and leaves the
		// tied M's in the place the board gave them.
		{ItemID: "big", Title: "Chart", Assignees: []string{"kvaps"}, Size: SizeL},
		{ItemID: "mid-a", Title: "Report", Assignees: []string{"kvaps"}, Size: SizeM},
		{ItemID: "mid-b", Title: "Notes", Assignees: []string{"kvaps"}, Size: SizeM},
		{ItemID: "small", Title: "Record", Assignees: []string{"kvaps"}, Size: SizeS},
		// Not in hand, so not in the answer: finished, parked, somebody's.
		{ItemID: "done", Title: "Closed", Assignees: []string{"kvaps"}, Progress: 100},
		{ItemID: "parked", Title: "Later", Assignees: []string{"kvaps"}, Parked: true},
		{ItemID: "theirs", Title: "Not mine", Assignees: []string{"ann"}, Size: SizeS},
	}}
	if got, want := idsOf(FinishFirst(b, "kvaps", today)), []string{"small", "mid-a", "mid-b", "big"}; !slices.Equal(got, want) {
		t.Fatalf("FinishFirst = %v, want %v", got, want)
	}
	if got := CarriedPoints(b, b.Cards[0]); got != 4 {
		t.Errorf("CarriedPoints(big) = %d, want 4", got)
	}
	if got := FinishFirst(b, "ann", today); len(got) != 1 || got[0].ItemID != "theirs" {
		t.Errorf("FinishFirst(ann) = %v, want her one card", idsOf(got))
	}
	if got := FinishFirst(b, "nobody", today); len(got) != 0 {
		t.Errorf("FinishFirst(nobody) = %v, want nothing", idsOf(got))
	}
}

// An umbrella in hand weighs its OPEN children — the LoadNow accounting —
// so the last pieces of a split card are the cheap close they are.
func TestFinishFirstWeighsAnUmbrellaByItsOpenChildren(t *testing.T) {
	t.Parallel()
	today := "2026-09-02"

	b := Board{Cards: []Card{
		{ItemID: "flat", Title: "Report", Assignees: []string{"kvaps"}, Size: SizeM},
		{ItemID: "umbrella", Title: "Chart", Assignees: []string{"kvaps"}, Size: SizeL},
		{ItemID: "piece-done", Title: "Piece", Parent: "umbrella", Assignees: []string{"kvaps"}, Size: SizeL, Progress: 100},
		{ItemID: "piece-open", Title: "Piece", Parent: "umbrella", Assignees: []string{"kvaps"}, Size: SizeS},
	}}
	if got := CarriedPoints(b, b.Cards[1]); got != 1 {
		t.Fatalf("CarriedPoints(umbrella) = %d, want 1 (the open child alone)", got)
	}
	if got, want := idsOf(FinishFirst(b, "kvaps", today)), []string{"umbrella", "flat"}; !slices.Equal(got, want) {
		t.Fatalf("FinishFirst = %v, want the umbrella (1 point open) before the flat M %v", got, want)
	}
}

func idsOf(cards []Card) []string {
	ids := make([]string, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ItemID)
	}
	return ids
}
