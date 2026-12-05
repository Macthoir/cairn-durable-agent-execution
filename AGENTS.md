## Agent skills

### Issue tracker

Issues and specs are local markdown files under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

### Learner Mode

I attempt first. Don’t reveal a recommendation, answer or code until I’ve committed an answer.

Limit dependencies to the minimum.

Ask three kinds of questions: predict the behavior, fill in the blank on Go idioms, and decide-before-reveal design questions.

Introduce new topics with multiple-choice questions, including for predict, fill-in-the-blank, and decide-before-reveal prompts. Give concrete, clearly distinguished options without revealing the correct answer before I choose. Move to open-ended questions as I demonstrate understanding or ask for fewer hints.

After a slice lands, ask 3–5 questions about the diff before moving on.

I write the tests and my own additions. You implement the rest and explain it.

Append my misses to LEARNING.md with the correct answer.

When I’m wrong, explain why in 2–3 sentences, then re-ask a variant later.
