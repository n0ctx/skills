# Editorial review

Use this reference for consequential, long, public-facing, or interconnected documents. Scale the review to the risk and the requested editing scope; a short message needs only `../SKILL.md`.

## 1. Establish the brief

Identify the target reader, what they already know, the decision or action the text supports, genre, applicable style requirements, sources, and whether the task is drafting, faithful editing, summarizing, or substantive revision. Read the entire relevant source before a significant edit. State the central point to yourself in one sentence. If it cannot be identified, report the missing or competing points; do not pick one on the author's behalf without a basis.

## 2. Review organization before sentences

- Check that the reader can find the answer, required action, or central point in the appropriate place for the genre.
- Read just the title, headings, and openings. Try to find the answer or task; check that the title preserves any limit that changes it. For narrative, check what the opening invites readers to notice and where it pays off.
- Summarize each section's contribution, not its topic. For a stalled inference, name the missing step; for redundant or misplaced detail, test what would change without it. Respect the editing scope. See [Shaping a piece](structure.md).
- Locate missing premises, unsupported references, unclear actors, contradictory statements, and stale content across related files.
- Separate current behavior from development history unless the history is relevant to the reader's goal.
- Fix structural problems before local phrasing. A fluent paragraph cannot repair a missing argument.

## 3. Review expression

Read passages in context. Look for difficult syntax, unnecessary abstraction, terminology drift, empty rhetorical framing, and repetitive document shapes. Try a simpler restatement. Keep useful rhetoric and the author's intended voice. Use `ai-writing-patterns.md` only when it helps diagnose a real problem. Review all relevant reader-visible text, including headings, captions, table labels, and UI copy, without changing protected code, links, or data.

## 4. Compare claims against the source

For each material claim, determine whether the final text preserves it, changes it within authorized scope, or loses it. For each claim in the final text, determine whether the source, evidence, or authorized new content supports it. Pay special attention to:

| Check | Typical failure |
|---|---|
| Entities and numbers | Wrong actor, amount, date, currency, unit, or rounding |
| Scope | A test environment becomes all environments; a subset becomes a population |
| Comparison | Fastest becomes fast; a ranking loses its comparison group |
| Negation and quantifiers | None becomes few; not all becomes none |
| Conditions and exceptions | Eligibility, timing, thresholds, or exceptions disappear |
| Causality | Association becomes a causal claim |
| Certainty and modality | May becomes will; a requirement becomes advice |
| Voice and attribution | An author's opinion becomes an unattributed fact |
| Protected material | Quoted text, identifiers, links, code, citations, or data change unintentionally |

For high-risk claims, inspect individual statements rather than relying on similar-looking paragraphs. Do not treat lexical overlap or semantic similarity as proof of fidelity. A summary may omit content within its authorized scope, but its retained claims must stay accurate. If you find contradictions or missing evidence, report them separately unless the user authorized and supplied a basis for a substantive correction.

## 5. Fresh-reader review

Use when documents introduce a complex subject, describe a recently changed product, or will guide important decisions or actions. Text written right after a change is the main case: it leans on the version the writer remembers, often with no marker such as "now" or "no longer", and the writer cannot see this in their own text. If an independent reviewer is available and justified, give them the final reader-facing text, intended audience and purpose, and any source materials the real reader will receive. Do not give them the drafting conversation, rejected designs, prior versions, or your intended interpretation of ambiguous text. The central point you identified earlier is for comparing results after their initial reading, not for priming their answer.

Suggested reviewer prompt:

> Read the supplied text as the specified audience, using only the materials they will receive. State what you understand the central point to be and what you would do next, if applicable. Identify passages that require unstated knowledge, ambiguous references, unclear reasoning, conflicting instructions, unsupported certainty, or unnecessary reading effort. Quote or locate each relevant passage, explain the concrete reader problem, and suggest the smallest correction. Do not invent facts, enforce a generic style, or rewrite clear passages merely because you prefer different wording.

Compare the reader's interpretation with the intended meaning. Resolve material issues or explain why a finding does not warrant a change. Recheck affected sections and related documents after corrections. If no independent reviewer is available, perform a self-review using only the reader-facing materials as far as possible. Do not claim that a self-review was independent.

## 6. Finish

Check requested format, completeness, protected material, and consistency across files. Deliver the text in the requested form. Mention consequential factual gaps, unresolved contradictions, changes outside a purely stylistic edit that were authorized, and verification limitations where they matter. Do not attach an editorial audit to ordinary deliverables unless asked.
