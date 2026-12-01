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
   visible beside what each person carries (cycle 4), and, since cycle 8,
   the limit's other half: MCP `finish_first` answers "what do I finish
   first" with the carried cards, lightest first, ties in board order — a
   full pair of hands gets an ORDER, not only a refusal — ahead of tools
   that add more surface. Next: the web UI's control for the limit
   (TeamsModal, beside the capacity), then the refusal that helps: a
   `wipLimit` answer that names what to drop (theme 2).
2. **A place, never a label — for order, and now for impact.** The fork
   keeps aeman's founding rule: no priority fields, no scores; a card's
   order is its place. Cycle 5 extended the same rule to the question this
   fork's owner keeps asking ("what is the business impact?"): impact is not
   a field on a card, it is the ROOT of the plan item tree the card stands
   in — the goal, initiative or epic at the top of its lineage — served as
   `status.why` on every card (H16). A card in no tree has no why: the
   board cannot say why it exists, and that absence is now a named,
   queryable fact rather than a silent gap — and, since cycle 6, a NUMBER:
   `members[].noWhy` counts each person's carried cards that answer
   nothing, beside `carrying`/`wip`, so "hands full" and "unjustified
   work" are one glance at the roster. Since cycle 7 the absence is ASKABLE
   too: `why=none` on any listing (REST query, watch, MCP `list_cards`)
   keeps exactly the unjustified work — the strategy board's loose strip
   alone, a backlog's unjustified rows. Next, in order: the `wipLimit`
   refusal naming the actor's no-why cards ("hands full — and these three
   answer nothing"); the web UI showing a card's why, and reading
   "Ungrouped" as "no why".
3. **Agent ergonomics.** The fork's user is an agent acting for one person.
   Surfaces that an agent can read and act on matter more than visual ones:
   MCP tools, precise refusal codes, design docs that pin behavior in one
   place. `status.why` already rides every card the MCP serves (`get_card`,
   `list_cards`) with no second door to drift; the `why=none` filter is its
   agent door.
4. **Small green verticals.** Every cycle ends with `go build`, `go vet`,
   the unit tests, golangci-lint and the web build all green on the slice it
   touched. An untested rule is not a rule.

## Not going there

- No upstream sync, no pull requests, no reviews — the loop pushes.
- No priority labels or scores: reintroducing them would re-litigate a
  decision aeman already made for a recorded reason. Impact is a place in
  the tree; a card with no why is not scored low, it is unanswered.
- No API/MCP/UI door for a rule before the rule itself exists, is pinned in
  the design docs and is tested — doors multiply surfaces, and a surface
  per rule is how the upstream web UI drifted (cycle 2's bug).
- The why refuses nothing on its own: taking an unjustified card into work
  stays allowed (a review of one, especially). The board's job is to make
  the absence visible where decisions happen, not to gatekeep.
