package board

import "testing"

// A card's WHY is the root of the plan item tree it stands in — the goal,
// initiative or epic at the top of its lineage, the one place the board
// records why the work exists (docs/design/hierarchy.md, H16). The backlog
// says WHEN by position; the tree says WHY by place. A card in no tree has
// no why: the board cannot say why it exists, and that absence is the answer
// the Strategy board already draws as loose work (H9).

func whyOf(t *testing.T, b Board, id string) (Card, bool) {
	t.Helper()
	c, ok := Find(b, id)
	if !ok {
		t.Fatalf("%s not on the board", id)
	}
	return NewIndex(b).Why(c)
}

func TestACardsWhyIsTheRootOfItsTree(t *testing.T) {
	t.Parallel()
	b := hierarchyBoard()
	for id, want := range map[string]string{
		// The ROOT answers, not the nearest plan item: the task under the
		// epic stands in the goal's tree, and so does the epic itself.
		"t1":   "goal",
		"p1":   "goal", // straight under the initiative; the goal is still the root
		"t2":   "goal",
		"epic": "goal",
		"init": "goal",
		// A subtask rides its task's chain: the task parent is not a plan
		// item, the root above it is.
		"t1a": "goal",
		// A root plan item is its own why: it is where the why is recorded.
		"goal":  "goal",
		"empty": "empty",
	} {
		got, ok := whyOf(t, b, id)
		if !ok || got.ItemID != want {
			t.Errorf("Why(%s) = %q, %v; want %q, true", id, got.ItemID, ok, want)
		}
	}
}

func TestACardInNoTreeHasNoWhy(t *testing.T) {
	t.Parallel()
	b := hierarchyBoard()
	for _, id := range []string{
		"t3",  // a loose task: no parent at all
		"t3a", // a subtask of a loose task: a task parent is no plan item
	} {
		if got, ok := whyOf(t, b, id); ok {
			t.Errorf("Why(%s) = %q, true; want no why", id, got.ItemID)
		}
	}
}

// A REVIEW card hangs under nothing of its own: its why is the reviewed
// task's, exactly as its lineage is the task's planning chain — a stray
// parent written on the review card by a direct writer is not consulted.
func TestAReviewCardsWhyIsItsTasks(t *testing.T) {
	t.Parallel()
	b := hierarchyBoard()
	b.Cards = append(b.Cards,
		Card{ItemID: "rv1", Title: "review: Invoices", ReviewOf: "t1", Team: "alpha"},
		Card{ItemID: "rv3", Title: "review: Fix build", ReviewOf: "t3", Team: "alpha"},
		Card{ItemID: "rvg", Title: "review: gone", ReviewOf: "gone", Team: "alpha"},
		Card{ItemID: "rvs", Title: "review: stray", ReviewOf: "t3", Parent: "goal", Team: "alpha"},
		Card{ItemID: "rvr", Title: "review: review", ReviewOf: "rv1", Team: "alpha"},
	)
	if got, ok := whyOf(t, b, "rv1"); !ok || got.ItemID != "goal" {
		t.Errorf("Why(rv1) = %q, %v; want the task's root goal", got.ItemID, ok)
	}
	if got, ok := whyOf(t, b, "rv3"); ok {
		t.Errorf("Why(rv3) = %q, true; want no why — the reviewed task is loose", got.ItemID)
	}
	if got, ok := whyOf(t, b, "rvg"); ok {
		t.Errorf("Why(rvg) = %q, true; want no why — the reviewed task is gone", got.ItemID)
	}
	if got, ok := whyOf(t, b, "rvs"); ok {
		t.Errorf("Why(rvs) = %q, true; a review card's stray parent is not its why", got.ItemID)
	}
	// A review of a review is a stray state no door writes (H2); it must not
	// hang or loop the walk, and it answers no why of its own.
	if got, ok := whyOf(t, b, "rvr"); ok {
		t.Errorf("Why(rvr) = %q, true; want no why for a review of a review", got.ItemID)
	}
}

// The walk is bounded: a parent cycle written straight into the repository
// must not hang the reader (Lineage already stops on a repeat).
func TestWhyStopsOnAParentCycle(t *testing.T) {
	t.Parallel()
	b := NewBoard([]Card{
		{ItemID: "a", Title: "A", Type: TypeEpic, Parent: "b"},
		{ItemID: "b", Title: "B", Type: TypeEpic, Parent: "a"},
		{ItemID: "t", Title: "task", Parent: "a"},
	})
	if _, ok := whyOf(t, b, "t"); !ok {
		t.Error("a task under a cycled epic pair still reads a root")
	}
}

// The one-card form is the same answer over a fresh index.
func TestWhyTheOneCardFormAgrees(t *testing.T) {
	t.Parallel()
	b := hierarchyBoard()
	for _, id := range []string{"t1", "goal", "t3", "empty"} {
		c, _ := Find(b, id)
		viaIndex, okIndex := NewIndex(b).Why(c)
		viaBoard, okBoard := Why(b, c)
		if okIndex != okBoard || viaIndex.ItemID != viaBoard.ItemID {
			t.Errorf("Why(%s): index (%q, %v) != board (%q, %v)", id, viaIndex.ItemID, okIndex, viaBoard.ItemID, okBoard)
		}
	}
}
