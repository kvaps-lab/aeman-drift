package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aenix-io/aeman/pkg/apiserver"
	"github.com/aenix-io/aeman/pkg/board"
	"github.com/aenix-io/aeman/pkg/boardservice/boardservicetest"
)

// A lead sets a person's capacity through the roster endpoint and gets the
// board back with the number beside the person — derived until then, theirs
// from now on. A number that could not be a week is 422; a body that says
// nothing is 400.
func TestAPIPatchPersonSetsTheCapacityTheBoardMeasuresAgainst(t *testing.T) {
	today := board.TodayIso()
	fake := boardservicetest.New([]board.Card{
		{ItemID: "c1", Team: "alpha", Assignees: []string{"tym83"}, Size: board.SizeL, SprintStart: today},
	}, map[string]board.SprintState{"alpha": {Current: today, ItemID: "s1"}})
	srv := apiServer(t, Options{}, fake)

	rec := do(t, srv, http.MethodPatch, "/api/v1/people/tym83", `{"capacity":40}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var info apiserver.BoardInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	var m apiserver.Member
	for _, x := range info.Metadata.Members {
		if x.Login == "tym83" {
			m = x
		}
	}
	if m.Capacity != 40 || m.Load != 4 {
		t.Fatalf("member = %+v, want capacity 40 (set), load 4", m)
	}

	if rec := do(t, srv, http.MethodPatch, "/api/v1/people/tym83", `{"capacity":-5}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a negative capacity answers 422, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := do(t, srv, http.MethodPatch, "/api/v1/people/tym83", `{}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("a body naming nothing to set answers 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

// The same door sets the person's wip limit — alone or beside the capacity —
// and the board comes back with it beside their carrying: the number a take
// is refused by, visible before the take. A number that could not be a
// person's hands is 422.
func TestAPIPatchPersonSetsTheWipLimit(t *testing.T) {
	today := board.TodayIso()
	fake := boardservicetest.New([]board.Card{
		{ItemID: "c1", Team: "alpha", Assignees: []string{"tym83"}, Size: board.SizeL, SprintStart: today},
	}, map[string]board.SprintState{"alpha": {Current: today, ItemID: "s1"}})
	srv := apiServer(t, Options{}, fake)

	rec := do(t, srv, http.MethodPatch, "/api/v1/people/tym83", `{"capacity":40,"wip":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var info apiserver.BoardInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	var m apiserver.Member
	for _, x := range info.Metadata.Members {
		if x.Login == "tym83" {
			m = x
		}
	}
	if m.Wip != 3 || m.Carrying != 1 || m.Capacity != 40 {
		t.Fatalf("member = %+v, want wip 3 beside carrying 1, capacity 40", m)
	}

	if rec := do(t, srv, http.MethodPatch, "/api/v1/people/tym83", `{"wip":100}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a wip that is not a person's hands answers 422, got %d: %s", rec.Code, rec.Body.String())
	}
	// Wip alone is a whole patch: the number moves, the capacity stays.
	rec = do(t, srv, http.MethodPatch, "/api/v1/people/tym83", `{"wip":0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("wip alone: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// A fresh info, not a reuse: a taken-back number is an ABSENT key, and
	// unmarshalling over the old value would leave it standing.
	var cleared apiserver.BoardInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &cleared); err != nil {
		t.Fatal(err)
	}
	for _, x := range cleared.Metadata.Members {
		if x.Login == "tym83" {
			m = x
		}
	}
	if m.Wip != 0 || m.Capacity != 40 {
		t.Fatalf("member = %+v, want the limit taken back and the capacity kept", m)
	}
}
