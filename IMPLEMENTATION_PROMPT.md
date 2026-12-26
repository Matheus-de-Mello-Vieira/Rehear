# Initial Codex session prompt

Use this prompt in a new session rooted in the intended project repository, after copying the starter Markdown files into it.

---

Implement the initial version of Echo for Mac, a minimal offline voice-practice recorder, using the specification artifacts in this repository. This is spec-driven development, not an invitation to invent product features.

Read `AGENTS.md`, `README.md`, `SPEC.md`, `DESIGN.md`, `ACCEPTANCE.md`, and `TASKS.md` in full. Treat the product specification as normative. Start by inspecting repository state and identifying conflicts, assumptions, the actual macOS/CPU/build environment, and the provisional choices that need review. Use the draft defaults as working assumptions for reversible implementation choices; do not silently promote them to user-approved decisions. Raise material scope or irreversible decisions before changing the baseline.

First execute the native feasibility spike (T01) if the environment is an Intel Mac with the necessary permissions. Validate the proposed Go/Fyne/Malgo combination, input events, microphone permission flow, audio capture/playback, topmost support and save-dialog behavior. Pin compatible versions based on evidence. If hardware or authorization is unavailable, report precisely what is blocked; proceed with platform-independent state machine, export encoder, fake backend tests and other work that can be genuinely verified. Do not fabricate native results or claim that a mock test proves native compatibility.

Then implement milestones in dependency order with small, coherent changes. Prioritize the main workflow: toggle start/stop, automatic playback, repeated recording, Hold mode, explicit WAV export and persistent preferences. Keep one in-memory recording, no recording history, no automatic audio writes, no network and no speech analysis. Preserve standalone Intel macOS `.app` delivery. Do not introduce a backend, database, Python, Node, FFmpeg, Electron or unnecessary abstractions.

Keep `TASKS.md` accurate and add an acceptance report recording actual PASS / FAIL / NOT RUN outcomes, commands, versions, and native environment details. Use automated tests with a fake audio backend and perform the manual acceptance checks when authorized and available. Do not run unattended microphone capture; use deliberate user interaction for real audio tests and avoid retaining actual voice samples outside explicit saves.

At the end, report what was implemented, how to build/package/install it, test results, native validation status, unapproved assumptions and any blockers. Do not push commits or change unrelated files. If the design needs to change to satisfy the specification, document the reason and update the design/affected test cases; never silently weaken a product requirement.
