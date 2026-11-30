package board

import "testing"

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
