# OpenSpec

Read with [AGENTS.md](../AGENTS.md). Use the standard `spec-driven` schema and
[project config](../openspec/config.yaml). Skills are optional; agents can use
the CLI directly.

## Workflow

1. Research the affected code, existing specs and active changes. Reuse a
   relevant change rather than creating a duplicate.
2. Write the change artifacts below before implementation. Resolve questions
   that materially affect behavior or scope. If asked only for research or a
   plan, stop there; if implementation is already authorized, proceed.
3. Implement against the specs and tasks. Update the artifacts when decisions
   change. Check off tasks only after their completion checks pass; leave
   blocked checks open and explain why.
4. Review the implementation against the specs and run the relevant checks
   from the repository guides. Archive completed changes: merge their deltas
   into `openspec/specs/` and retain their history in `changes/archive/`.

## Change artifacts

Each change lives in `openspec/changes/<kebab-case-name>/`.

| File | Content |
| --- | --- |
| `proposal.md` | Why, scope, affected capabilities and concise research findings with source paths. |
| `specs/<capability>/spec.md` | Observable requirements and scenarios; deltas against current specs. |
| `design.md` | Consequential decisions, affected boundaries, alternatives and risks, when needed. |
| `tasks.md` | Ordered `- [ ]` tasks, each with a completion check. |

Use the schema's templates and skip rules. Keep parser headings and keywords
as OpenSpec defines them. When a capability has no current spec, introduce its
researched requirements through `ADDED Requirements`. Build coverage as work
touches capabilities; do not bulk-convert other documents.

## CLI

Run from the repository root with the [OpenSpec CLI](https://openspec.dev/docs/cli)
installed. For setup without skills, use `openspec init --tools none`.
