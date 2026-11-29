package boardservice

import (
	"context"
	"errors"
	"fmt"

	"github.com/aenix-io/aeman/pkg/board"
)

// ErrNobodyToTake is a Take with no actor: the gesture is "I take this", and
// a request that names nobody has nobody to give the card to.
var ErrNobodyToTake = errors.New("take needs a person to take the card: the request names nobody")

// ErrAlreadyInWork is a Take on a task already in work: Take is the backlog's
// gesture, and handing work somebody is doing to somebody else is the owner
// picker's (own with a person).
var ErrAlreadyInWork = errors.New("this task is already in work; hand it over with the owner picker")

// ErrSomebodysCard is a Take on a card somebody else is already named on:
// Take is "I take this", not "I take it from them" — handing it over is the
// owner picker's.
var ErrSomebodysCard = errors.New("somebody else is on this card; hand it over with the owner picker")

// ErrAlreadyFinished is a Take on finished work: there is nothing left to
// take into work.
var ErrAlreadyFinished = errors.New("this card is finished; there is nothing to take into work")

// ErrWipLimit is a Take that would put more open work on the actor than
// their roster's wip allows: the limit is the most open cards they may
// carry at once, and their hands are full.
var ErrWipLimit = errors.New("you are carrying as many open cards as your roster allows; finish something before taking more")

// wipGuard is the Take gesture's work-in-progress limit (docs/design/backlog.md
// "Taking"): the actor's roster file may name the most open cards they may
// carry at once (users/<login>.yaml, `wip:`), and a take that would put one
// more open card on them than that is refused before anything is written.
// Zero — the default — is "nobody has said", and the board refuses nothing:
// an invented limit would read as a rule somebody agreed to
// (board.WipOfPerson, the same reason the board does not invent a capacity).
func wipGuard(b board.Board, actor string) error {
	limit := board.WipOfPerson(b, actor)
	if limit == 0 {
		return nil
	}
	if carrying := board.CarryingNow(b, board.TodayIso())[actor]; carrying >= limit {
		return fmt.Errorf("%w: %d of %d", ErrWipLimit, carrying, limit)
	}
	return nil
}

// Take is the backlog's own gesture, "I take this into work" (K11,
// docs/design/backlog.md "Taking"). The ACTOR — whoever makes the request,
// the identity every write records as its author — gets the card on its OWN
// team (a card of the no-team group stays in it): a parked task is taken
// into work the way `own` with a person takes it (today, the planned band,
// the team's sprint, out of the backlog), and a review nobody has taken makes
// the actor its reviewer (K10), and a GOAL, an INITIATIVE or an EPIC — the
// Backlog's Epics mode — makes the actor its owner (takePlanItem). Every
// refusal fires before anything is
// written: a subtask, a review somebody already has and a parked card
// somebody else is named on are not the actor's to take; finished work has nothing left to
// take; a task already in work is handed over with the owner picker.
func (s *Service) Take(ctx context.Context, boardID string, itemID string) error {
	actor := board.ActorFrom(ctx)
	if actor == "" {
		return ErrNobodyToTake
	}
	b, card, err := s.loadCard(ctx, boardID, itemID)
	if err != nil {
		return err
	}
	if board.IsPlanning(card) {
		return s.takePlanItem(ctx, b, card, actor)
	}
	if board.Complete(card.Stage, card.Progress) {
		return fmt.Errorf("%w: %q", ErrAlreadyFinished, card.Title)
	}
	if card.ReviewOf != "" {
		if !board.NeedsReviewer(card) {
			return fmt.Errorf("%w: %q", ErrOwnerFollowsLink, card.Title)
		}
		if err := wipGuard(b, actor); err != nil {
			return err
		}
		return s.takeReview(ctx, b, card, actor)
	}
	if board.IsSubtask(b, card) {
		return fmt.Errorf("%w: %q", ErrOwnerFollowsLink, card.Title)
	}
	if board.InWork(card) {
		return fmt.Errorf("%w: %q", ErrAlreadyInWork, card.Title)
	}
	// Parked with somebody else on it: not the taker's to take from them.
	for _, a := range card.Assignees {
		if a != actor {
			return fmt.Errorf("%w: %q is %s's", ErrSomebodysCard, card.Title, a)
		}
	}
	if err := wipGuard(b, actor); err != nil {
		return err
	}
	return s.ownByPerson(ctx, boardID, b, card, card.Team, actor)
}

// takePlanItem is Take on a goal, an initiative or an epic: "I answer for
// this" — the actor becomes its OWNER (O1), its team kept and nothing else
// written. One somebody else already owns is not theirs to take
// (ErrSomebodysCard): changing hands is the owner picker's.
func (s *Service) takePlanItem(ctx context.Context, b board.Board, card board.Card, actor string) error {
	if card.Owner != "" && card.Owner != actor {
		return fmt.Errorf("%w: %q is %s's", ErrSomebodysCard, card.Title, card.Owner)
	}
	ob, err := s.ownership()
	if err != nil {
		return err
	}
	return s.setOwner(ctx, ob, b, card, actor)
}
