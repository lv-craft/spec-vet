# spec-vet

An agent skill that interviews before coding, writes a minimal reviewable spec,
and only then generates Go code — with domain names, proportionate comments,
and a public eval to measure whether any of this actually helps.

> **Status: v0.2.0.** Two defects the maintainer hit using
> v0.1.0 — too many comments even with the skill, and code generated in
> Portuguese by imitating the instructions — became hard rules: identifiers
> and comments in English by default (Portuguese only at the user-facing
> edge or where the repo already uses it) and a countable comment budget
> (1-line godoc, total comment budget measured by script: 2 + 2/file + 8%, no justification
> list on delivery). The eval protocol is
> already in this repository, but no results have been measured or published.
> Any number this project shows in the future will come with the raw data and
> the method that produced it.

*Portuguese is the primary language of this project — see the
[main README](README.md). The Brazilian community comes first; this file is the
English equivalent.*

## The problem

AI-generated code usually compiles and passes tests, but arrives in review
with three recurring vices: **verbosity** (comments narrating the obvious line
by line, unrequested helpers and abstractions), **generic names** (`data`,
`result`, `info`, `manager`, `helper` — names that would be equally "right" in
any other program and therefore say nothing about this one), and **no
standardization** (every task in a different style, with no clear contract of
what was decided, what is out of scope, and how behavior will be verified).

Worse, the agent starts coding before the expensive-to-reverse decisions are
clear: public signatures, error semantics, cancellation, idempotency. Asking
first costs a few lines; fixing later costs a rewrite.

## The hypothesis (stated, not measured)

The goal is for diffs produced with the skill to be hard to tell apart, in a
blind review, from diffs by an experienced Go developer — and, more
importantly, to be approved without change requests at a comparable rate.

That is a **hypothesis and a goal**, not a result. It will be tested by the
[public eval](eval/PROTOCOL.md): blind review of diffs with and without the
skill, plus deterministic metrics (detectable generic names, narration-comment
density, lint findings, compiles first try, task tests, questions asked and
how many changed the spec). Until the eval runs, this README promises no token
savings, no quality gains, and no "indistinguishable from a senior" — only the
process below and open measurement, even if the result is modest.

## How it works

```
request
  → 0. Triage      task size decides the ceremony
  → 1. Inspect     facts come from the repository, never from asking the user
  → 2. Grill       short interview, only expensive-to-reverse decisions
  → 3. Minimal spec  one-page contract, reviewable before code
  → 4. Code        naming, comment, and Go idiom rules
  → 5. Check       lint + spec tests; at most 2 fix cycles
  → 6. Delivery    diff + decisions made + test evidence
```

**Triage and fast lane.** A bugfix with a reproducing test, a
behavior-preserving refactor, a reversible internal change, or a throwaway
spike skips grill and spec entirely: zero questions, and the contract is the
test that fails before and passes after. The skill says out loud that it
skipped, and why.

**Capped grill.** For a normal task, at most **5 questions total**, each with
a recommendation attached (`Q1. … → I recommend: …`) so a "yes" accepts it.
Only questions whose answer is expensive to reverse or changes a contract get
in: public signatures, error semantics, `context`/timeouts, goroutine
ownership, interface-at-consumer vs. concrete type, idempotency. Facts the
repository can answer never become questions. When the cap is hit, the skill
records its assumptions and moves on — the cap never blocks the task.

**Minimal spec.** One file, one page at most: Go signatures of new or changed
APIs, error semantics, concurrency and lifecycle, invariants and limits,
explicit out-of-scope, and **acceptance as test names**
(`TestX_WhenY_ReturnsZ`). The spec is reviewable scaffolding, not an eternal
source of truth: afterwards the contract lives in the tests, which fail in CI
instead of rotting silently.

**Code.** Two rule fronts beyond Go idiom:

- *Names answer "what of the domain", not "what kind of thing it is"*:
  `taxableTotalCents`, not `result`; `pendingOrders`, not `data`. Short scope
  tolerates short names (`i`, `err`, `ctx`); long scope demands full names.
- *Comments explain contract and why, never narrate the code*: doc comments on
  exported APIs stating guarantees and failure modes; internal comments only
  when the reason for a choice is not visible in the code.

Mechanical checks (initialisms, stuttering, names too short for their scope,
project-banned identifiers) belong to the linter; judgment — no linter knows
`result` should be `invoiceTotal` — is reviewed by the skill on the diff
against the domain, with renames listed in the delivery.

## Examples

Three short before/after examples with compiling Go code, plus the
whole flow executed on a small task (in Portuguese):

1. [Generic naming → domain names](examples/01-nomenclatura.md)
2. [Narration comments → contract and why](examples/02-comentarios.md)
3. [Capped grill + minimal spec for a small task](examples/03-grill-e-spec.md)
4. [End-to-end smoke test: progressive discount, with real output](examples/04-smoke-test/README.md)

## Installation

spec-vet follows the open **Agent Skills** format: a folder with a
`SKILL.md` (short description always visible to the agent; the body loads
only when the skill triggers) plus reference files read on demand. There is
no proprietary registry and no server: this repository is the unit of
distribution, and the commands below install from it.

> **Trust note, before any channel:** a skill is instructions that run with
> your agent's and your user's permissions. Read the `SKILL.md` before
> installing — from any project, including this one. spec-vet is Markdown
> only: no scripts, no network, no secrets, no `allowed-tools`. Check for
> yourself: under 200 lines of body plus the cards in
> `skills/spec-vet/references/`.

### 1. `npx skills` (skills.sh)

Requires Node ≥ 22.20:

```sh
npx skills add lv-craft/spec-vet --skill spec-vet -a claude-code
```

`-a` picks the target agent. The skills.sh listing comes from the CLI's
install telemetry; to install without sending telemetry, run with
`DISABLE_TELEMETRY=1` (the CLI also honors `DO_NOT_TRACK=1`).

### 2. `gh skill` (GitHub CLI)

Requires `gh` ≥ 2.90; the command is in **public preview** and may change.
Read before installing, with preview:

```sh
gh skill preview lv-craft/spec-vet spec-vet
gh skill install lv-craft/spec-vet spec-vet --agent claude-code --scope project
```

`--agent` picks the agent, `--scope project|user` chooses between the
project and your user, and `--pin <tag-or-commit>` pins a version (e.g.
`--pin v0.2.0`) instead of following the default branch.

### 3. Claude Code plugin

This repository is a plugin and a marketplace at the same time
(`.claude-plugin/plugin.json` + `.claude-plugin/marketplace.json`):

```sh
claude plugin marketplace add lv-craft/spec-vet
claude plugin install spec-vet@spec-vet
```

Installed as a plugin, the skill is invocable as `/spec-vet:spec-vet`
(plugin namespace), on top of automatic triggering by description.

### 4. Manual, no tooling

Copy the whole `skills/spec-vet/` folder (the `SKILL.md` **and** the
`references/` folder inside it) into your agent's skills directory:

| Agent | Project destination |
|---|---|
| Claude Code | `.claude/skills/spec-vet/` |
| Codex | `.agents/skills/spec-vet/` |
| Cursor | `.cursor/skills/spec-vet/` |
| Gemini CLI | `.gemini/skills/spec-vet/` |
| GitHub Copilot | `.github/skills/spec-vet/` |

A global install (e.g. `~/.claude/skills/`) only exists on your machine: it
does not travel to cloud/remote sessions or to the rest of the team. For
the skill to apply everywhere the project runs, commit the folder into the
project. Manual invocation: `/spec-vet` in most agents, `$spec-vet` in
Codex — or let automatic triggering by description do the work.

## What's in v0.1 — and what isn't

**In:**

- The complete Go skill (`skills/spec-vet/`): triage/fast lane, grill
  capped at 5, minimal spec, naming and comment rules, check, and delivery
  with evidence — with 34 Go reference cards inside the skill folder
  itself, so installation carries everything along.
- A curated [`.golangci.yml`](.golangci.yml) (golangci-lint v2): a closed
  linter list, every choice and every exclusion commented. The skill
  offers the config; it never imposes it.
- The examples above, including the executed smoke test with real output.
- The [public eval protocol](eval/PROTOCOL.md), so measurement is open and
  reproducible from day one.

**Not in:**

- **MCP.** A local MCP server only lands in a v0.2 if the eval shows it
  improves some measured number. No measurement, no server.
- **Java.** Go is the first language; Java is the planned second, reusing the
  language-agnostic core in [`core/`](core/) (grill, spec, naming, comments,
  delivery). The structure is reserved in `skills/spec-vet-java/`, still
  without a `SKILL.md` — that is, not yet an installable skill.
- **Results.** No quality or token numbers have been measured yet. Anyone
  claiming otherwise on behalf of this project is making it up.

## Public eval

The protocol — tasks, with/without-skill conditions, blind review, metrics,
and raw-data format — lives in [eval/PROTOCOL.md](eval/PROTOCOL.md). Results,
when they exist, will be published with raw data versioned in this repository,
including if they are unfavorable. To propose an eval task or a new rule, see
[CONTRIBUTING.md](CONTRIBUTING.md) (in Portuguese).

## Feedback

Used spec-vet on a real project? Your report — good or bad — is what
decides what lands in the next version:

- [Usage report](https://github.com/lv-craft/spec-vet/issues/new?template=relato-de-uso.yml):
  context, what helped, what got in the way.
- [Skill bug](https://github.com/lv-craft/spec-vet/issues/new?template=bug.yml)
  and [rule suggestion](https://github.com/lv-craft/spec-vet/issues/new?template=regra.yml)
  (no source, no rule — see [CONTRIBUTING](CONTRIBUTING.md), in Portuguese).
- Questions or open-ended ideas: [Discussions](https://github.com/lv-craft/spec-vet/discussions).

## Credits and sources

- The decision-interview idea (grilling) is inspired by
  [Matt Pocock's](https://github.com/mattpocock/skills) work (`grill-me` /
  `grill-with-docs`). The implementation here is rewritten in our own words
  and adapted — question cap, fast lane, output straight into the spec — but
  the inspiration is his and is credited as such.
- The Go rules distill established public sources:
  [Effective Go](https://go.dev/doc/effective_go),
  [Google Go Style Guide](https://google.github.io/styleguide/go/), and
  [Uber Go Style Guide](https://github.com/uber-go/guide). A rule without a
  source does not get in (see CONTRIBUTING).

## License

[MIT](LICENSE) © 2026 Bruno Mendes.
