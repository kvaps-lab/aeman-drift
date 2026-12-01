package board

import "sort"

// CarryingNow is how much work a person is holding at this moment, counted
// across EVERY team.
//
// A board is nearly always read through a filter — one team's columns, one
// backlog — and a person is not. Somebody with four cards in the team
// on screen may have eleven altogether, and handing them a fifth is a
// decision made in the dark unless the whole number is in front of the
// reader. So this one ignores the filter on purpose.
//
// What counts is work that is theirs, open, and not parked in a backlog: a
// parked card is on no day board and is not what they are carrying today. A
// subtask rides its parent and is not a card of its own; a state card is the
// board's own bookkeeping.
func CarryingNow(b Board, today string) map[string]int {
	out := map[string]int{}
	planning := PlanningIDs(b)
	for _, c := range b.Cards {
		if carriedNow(c, today, planning) {
			out[c.Assignees[0]]++
		}
	}
	return out
}

// NoWhyNow is CarryingNow asked the why question: of the cards a person is
// carrying right now, how many stand in no plan item tree — the work the
// board cannot say why it exists (H16). It counts exactly the carried set,
// so the number stands beside carrying and wip as one glance: hands full,
// and how much of what is in them answers nothing.
func NoWhyNow(b Board, today string) map[string]int {
	out := map[string]int{}
	planning := PlanningIDs(b)
	ix := NewIndex(b)
	for _, c := range b.Cards {
		if carriedNow(c, today, planning) {
			if _, ok := ix.Why(c); !ok {
				out[c.Assignees[0]]++
			}
		}
	}
	return out
}

// carriedNow is the one rule behind CarryingNow and LoadNow: whether a card
// is on somebody's hands today. Counted or weighed, it has to be the same set
// of cards, or the number beside a person and the points beside them would
// describe two different days. A planning card is not work in hand, whoever
// owns it; a subtask rides its parent; a task under an epic is a task.
func carriedNow(c Card, _ string, planning map[string]bool) bool {
	if len(c.Assignees) == 0 || c.Assignees[0] == "" {
		return false
	}
	if IsPlanning(c) || IsSubtaskIn(c, planning) || IsStateTitle(c.Title) {
		return false
	}
	return !Complete(c.Stage, c.Progress) && !InBacklog(c)
}

// CarriedPoints is what one card still weighs IN HAND — the addend LoadNow
// sums: its own weight, or an umbrella's OPEN children's (carriedWith). It
// is the board's accounting of what is left, never discounted by progress:
// a card at 90% still weighs what it weighs until it is done.
func CarriedPoints(b Board, c Card) int { return carriedWith(kidsOf(b), c) }

// FinishFirst is the order that EMPTIES a person's hands: exactly the cards
// CarryingNow counts for them — theirs, open, not parked, the carriedNow set
// — lightest first by what each still weighs (CarriedPoints), ties in board
// order. The place breaks a tie, so the answer is the board's own and not a
// score: nothing here is derived but the weight somebody already recorded.
//
// It is the wip limit's other half (K11): the limit refuses NEW work while
// the hands are full, and this says which in-hand work closes first, so the
// hands empty fastest — finish before you start. Finished work is not in the
// set at all: a done card is closed, not scheduled.
func FinishFirst(b Board, login, today string) []Card {
	kids := kidsOf(b)
	planning := PlanningIDs(b)
	var out []Card
	for _, c := range b.Cards {
		if carriedNow(c, today, planning) && c.Assignees[0] == login {
			out = append(out, c)
		}
	}
	// b.Cards is the board's order, so a stable sort by weight leaves every
	// tie in the place the board already gave it.
	sort.SliceStable(out, func(i, j int) bool {
		return carriedWith(kids, out[i]) < carriedWith(kids, out[j])
	})
	return out
}
