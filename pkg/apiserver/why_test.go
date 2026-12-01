package apiserver

import (
	"net/url"
	"slices"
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

// The absence is also ASKABLE (H16): why=none on a listing keeps exactly the
// cards standing in no plan item tree — the unjustified work — read off the
// same rule status.why serves, so a listing never disagrees with a card
// about its answer. On the strategy view that is precisely the loose work
// below the tree (H9); on the backlog it is the unjustified parked work; on
// any view it ANDs with the other field selectors. A planning card is never
// kept: it is the why.
func TestTheWhyNoneFilter(t *testing.T) {
	t.Parallel()
	b := hierarchyBoard()
	b.Cards = append(b.Cards,
		// A review rides the reviewed task's why, on a listing as on the
		// resource — one of a tree task, one of loose work.
		board.Card{ItemID: "rv", Title: "review: Invoices", ReviewOf: "t1", Team: "alpha"},
		board.Card{ItemID: "rv-loose", Title: "review: Loose", ReviewOf: "loose", Team: "alpha"},
		// Parked work: one under the epic, one loose.
		board.Card{ItemID: "shelf", Title: "Parked in tree", Parent: "epic", Team: "alpha", Parked: true},
		board.Card{ItemID: "bin", Title: "Parked loose", Team: "alpha", Parked: true},
	)
	ids := func(sel Selector) []string {
		var out []string
		for _, c := range FilterCards(b, sel) {
			out = append(out, c.ItemID)
		}
		return out
	}
	// The whole board narrowed: exactly the loose work — the loose task, its
	// subtask and the review of it — in board order.
	if got, want := ids(Selector{View: "all", Why: "none"}),
		[]string{"loose", "loose-sub", "rv-loose", "bin"}; !slices.Equal(got, want) {
		t.Errorf("all why=none = %v, want %v", got, want)
	}
	// The Strategy board's loose-work strip is what the filter keeps; the
	// tree — plan items, tasks, subtasks, the review of one — goes.
	if got, want := ids(Selector{View: "strategy", Why: "none"}),
		[]string{"loose", "loose-sub", "bin"}; !slices.Equal(got, want) {
		t.Errorf("strategy why=none = %v, want %v", got, want)
	}
	// The backlog's unjustified rows: the parked loose task, not the parked
	// one under the epic.
	if got, want := ids(Selector{View: "backlog", Team: "alpha", Why: "none"}), []string{"bin"}; !slices.Equal(got, want) {
		t.Errorf("backlog why=none = %v, want %v", got, want)
	}
	// A person's unjustified work: dev's day board holds the tree task and
	// the loose one; the filter leaves the loose one (its subtask rides).
	if got, want := ids(Selector{View: "me", User: "dev", Why: "none"}), []string{"loose", "loose-sub"}; !slices.Equal(got, want) {
		t.Errorf("me why=none = %v, want %v", got, want)
	}
	// AND with the other selectors: alpha's loose work, and nobody's under
	// another team.
	if got, want := ids(Selector{View: "all", Team: "alpha", Why: "none"}),
		[]string{"loose", "loose-sub", "rv-loose", "bin"}; !slices.Equal(got, want) {
		t.Errorf("all team=alpha why=none = %v, want %v", got, want)
	}
	if got := ids(Selector{View: "all", Team: "beta", Why: "none"}); len(got) != 0 {
		t.Errorf("all team=beta why=none = %v, want none", got)
	}
	// No filter, no narrowing: the strategy board's own listing stands (the
	// two parentless review cards are not drawn there at all — H9's rule,
	// not the filter's).
	if got, want := ids(Selector{View: "strategy"}),
		[]string{"goal", "init", "epic", "t1", "t1a", "loose", "loose-sub", "shelf", "bin"}; !slices.Equal(got, want) {
		t.Errorf("strategy without why = %v, want %v", got, want)
	}
}

// H16 — the why selector is parsed with the listing's other selectors and a
// value the rule does not have is refused, never read as no filter; an empty
// one is no filter, like status=.
func TestTheWhySelectorIsReadAndChecked(t *testing.T) {
	t.Parallel()
	sel, err := ParseSelector(url.Values{"view": {"strategy"}, "why": {"none"}})
	if err != nil || sel.Why != "none" {
		t.Fatalf("parsed %+v, %v", sel, err)
	}
	if _, err := ParseSelector(url.Values{"why": {"tree"}}); err == nil {
		t.Fatal("an unknown why was accepted")
	}
	if _, err := ParseSelector(url.Values{"why": {""}}); err != nil {
		t.Fatalf("an empty why is no filter: %v", err)
	}
	// The strategy filter turns on the server's membership answers (the
	// listing carries no ancestors to read a why off); the day boards stay
	// mirrored, like every field selector there.
	if (Selector{View: "strategy", Why: "none"}).Mirrored() {
		t.Error("a why-filtered strategy is mirrored by the client")
	}
	if !(Selector{View: "me", Why: "none"}).Mirrored() {
		t.Error("a why-filtered Me board lost its mirror")
	}
}
