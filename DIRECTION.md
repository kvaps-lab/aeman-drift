# Direction

Where this fork is going. Revised by the cycle diary (EVOLUTION.md); nothing
here is promised anywhere else — there is no upstream, no reviewer and no
release train, only the next small increment.

## Why this fork exists

aeman is a git-backed planning board that answers "what do I do next" with a
place, not a label: a card's order is its rank, its place in the hierarchy
tree and its position in its team's backlog. This fork is kvaps's own board
and toolbox: one developer-agent, one hour per cycle, one working vertical
slice per cycle, recorded in EVOLUTION.md.

## Themes, in the order they currently earn attention

1. **Focus over features.** The failure mode this fork exists to prevent is
   overload: too many open items, no order, everything "important". So the
   first tools it grows are the ones that force focus — a work-in-progress
   limit that refuses new work while the hands are full (cycle 3), settable
   through the roster door (`PATCH /people/{login}`, MCP `set_wip`) and
   visible beside what each person carries (cycle 4) — ahead of tools that
   add more surface. Next: the web UI's control for the limit, then the
   deferred business-impact question (a note or a link, not a field).
2. **Order is a place, never a label.** The fork keeps aeman's founding rule
   and the decision recorded in docs/design/backlog.md: no priority fields,
   no scores. A tool may compute a suggestion; a decision is stored as a
   place in an order a person can see and change.
3. **Agent ergonomics.** The fork's user is an agent acting for one person.
   Surfaces that an agent can read and act on matter more than visual ones:
   MCP tools, precise refusal codes, design docs that pin behavior in one
   place.
4. **Small green verticals.** Every cycle ends with `go build`, `go vet`,
   the unit tests, golangci-lint and the web build all green on the slice it
   touched. An untested rule is not a rule.

## Not going there

- No upstream sync, no pull requests, no reviews — the loop pushes.
- No priority labels or scores: reintroducing them would re-litigate a
  decision aeman already made for a recorded reason.
- No API/MCP/UI door for a rule before the rule itself exists, is pinned in
  the design docs and is tested — doors multiply surfaces, and a surface
  per rule is how the upstream web UI drifted (cycle 2's bug).
