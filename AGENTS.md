# Agent instructions

## Objective

Implement the small offline voice-practice recorder described in `docs/project/SPEC.md`. Preserve the normal record → listen → repeat loop. Do not build a voice-analysis product.

## Authority and process

1. Read `README.md` and the specification, design, acceptance, and task documents in `docs/project/` before changing code. Inspect repository and git status first.
2. `docs/project/SPEC.md` controls product behavior; `docs/project/DESIGN.md` proposes technical choices; `docs/project/ACCEPTANCE.md` defines verification. If they conflict, report the discrepancy and resolve it explicitly. Do not silently change requirements. Keep stable IDs and update affected acceptance cases when approved specification changes occur.
3. Work in small milestones, beginning with the feasibility spike. Prefer the smallest working design. Add tests for pure behavior and failure paths; use fake audio devices for deterministic tests. Do not use real microphones in unattended automated tests.
4. Pin dependencies after verifying compatibility. Do not add frameworks, services, third-party encoders, code generation or unrelated infrastructure without a clear need and documented rationale. No analytics, transcription, AI, cloud or audio analysis.
5. Never intentionally persist audio except explicit export. Do not log samples or create routine temp WAV files. Do not weaken OS security settings, request unrelated permissions, or silently bypass microphone authorization.
6. Maintain one logical state owner, bounded buffer, and clear native resource ownership. Avoid blocking callback threads or UI thread, and prevent stale completion events. Do not claim thread-safety solely because tests pass on a mock.
7. Do not overwrite unrelated files, discard user work, or create commits/push unless explicitly requested. Keep changes scoped to this project.
8. If native macOS testing is unavailable, record NOT RUN and the exact commands/manual checks needed. Continue platform-independent tasks where possible; never claim a build, permission, device or packaging test passed without running it. Do not mark a milestone complete if its required evidence is missing.

## Definition of done

For each completed milestone, provide changed files, requirement IDs covered, test commands/results, unresolved issues and any decisions beyond the specification. At release, follow `docs/project/ACCEPTANCE.md`. The application must run from a packaged `.app` without a separate runtime; `go run` alone is insufficient. Do not add features beyond the baseline without approval.
