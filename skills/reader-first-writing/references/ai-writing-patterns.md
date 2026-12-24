# AI writing patterns

Read this when a passage still reads as formulaic after a normal revision, or when you need the language-specific patterns for Chinese or English. Each pattern is a symptom to check against the three questions in `../SKILL.md`, not a banned word or construction. One instance proves little; several in one passage are stronger evidence that the passage is formulaic. None of this identifies who or what wrote a text.

Every "Better" column assumes only the facts in "Before". If a vague sentence does not say what actually happened, do not invent a specific; keep the general claim, and ask for the detail if it matters.

## 1. Staging

The sentence performs a finding arriving instead of stating it. Check headings, openings, one-line paragraphs, and endings as well as body sentences.

| Pattern | Before | Better |
|---|---|---|
| Manufactured reversal | The real issue isn't the interface. It's that the service loses data. | The main problem is that the service loses data. |
| Suspense set-up | The numbers tell a surprising story: revenue fell 10%. | Revenue fell 10%. |
| Announced candor | To be completely honest, I would choose A. | I would choose A. |
| Empty significance | It is worth noting that latency dropped by 20%. | Latency dropped by 20%. |
| Dramatic fragments | One constraint. No compromise. A 50 ms limit. | The 50 ms limit is mandatory. |
| Heading that sells instead of naming | ## The Hidden Cost of Retries (the section shows that retries double the load during an outage) | ## Retries double the load during an outage |
| Concluding moral | The deployment requires no server. That is the power of simplicity. | The deployment requires no server. |
| Decorative metaphor | The funding gap is like a wall that keeps growing higher. | The funding gap keeps widening. |

When it earns its place: a contrast that corrects a belief the reader actually holds; a surprise the author genuinely had; a heading that states the section's finding, as in the row above, rather than a teaser or a verdict the section does not support; a metaphor that is the clearest available description; a closing line that states a fact, consequence, or next step rather than a moral.

## 2. Generic and inflated wording

| Pattern | Before | Better |
|---|---|---|
| Vague business verb | We will align on the deadline. | We will agree on the deadline. |
| Improvised term | This creates a reader-attention tax. | This makes the reader work harder. |
| Nominalized action | Perform an evaluation of the logs. | Evaluate the logs. |
| Adverb or adjective string | The importer reads CSV files quickly, cleanly, and reliably. | The importer reads CSV files quickly. (Keep whichever word the evidence supports; when editing, flag the others instead of deleting them.) |
| Inflated adjective | The feature provides comprehensive support for PDF and EPUB. | The feature supports PDF and EPUB. |
| Chatbot residue | Great question! Here's a clear and concise explanation: the file is read-only. | The file is read-only. |

Before deleting an adjective, check that it carries no claim. "Supports PDF, EPUB, and every other format we tested" carries scope; "comprehensive" alone carries none.

## 3. Certainty without support

Removing theatrical wording can leave a flatter but equally unsupported claim. Check strong verbs, absolute words, exclusive claims, and certainty implied by headings.

| Evidence on the page | Unsupported wording | When drafting | When editing |
|---|---|---|---|
| Tests passed in one environment | It works everywhere. | Name the environment tested. | Keep the claim; flag the gap. |
| Two metrics moved together | A caused B. | Report the association and its timing. | Keep; flag that cause is not shown. |
| Six options assessed, A ranked first | A is the best on the market. | Use the assessed group as the scope. | Keep; flag the scope. |
| A search found no defect | The product has no defects. | Say what the search covered. | Keep; flag. |
| A verified invariant | Only the owner can write. | Keep the certainty. | Keep the certainty. |

Do not add hedges to established facts, and do not downgrade a ranking or recommendation to sound careful. Do not ask the author to prove what they state from their own knowledge, such as why their team chose a vendor; flag only gaps visible on the page.

## 4. Compressed syntax and drifting terms

A shorter sentence can cost more to read.

- **Distant verb.** "The client, after retrying three times, waiting for the backoff, and checking its cached token, disconnects." → "The client retries three times, waits for the backoff, and checks its cached token. Then it disconnects."
- **Dropped "that".** "The tests show the worker retries failed jobs only after the lock expires." → "The tests show that the worker…" Short, common clauses read fine without it: "I think it's broken."
- **Elegant variation.** "The scheduler assigns the job. The coordinator then marks it as running." → "The scheduler assigns the job and marks it as running." Merge the names only when the source confirms they are one component.
- **Hidden actor.** "A decision was made to delay the launch." → "The board delayed the launch." Only when the source names the board.

## 5. Mechanical document shape

Read the whole document. Common defects: an introduction that only previews the headings; identical paragraph shapes; lists forced into three items; bold labels on every bullet; one decisive point and two routine ones given equal sections; a conclusion that repeats the introduction; headings and bullets in a reply that should be two sentences. Structure should follow the content: a three-step procedure stays a three-step list, and an executive summary stays when readers may not read further.

## 6. Context left over from drafting

The writer knows earlier versions, discarded options, and conversations the reader never saw. Markers like "now", "no longer", "the new", "as discussed", "option B", and "like before" help, but the leftover often has no marker at all: "Choose a layout on the right" still sitting in a guide after the layout picker moved to the top bar.

- "Use the new toggle at the top." → "Turn on Dark mode with the switch at the top of the Display page." (the interface is known)
- "We no longer email reports." → "Reports are on the Reports page." (current-state guide)
- Keep history where the reader needs it: "Version 5 replaces emailed reports with the Reports page. Save any reports you need from your inbox before upgrading." (migration guide)

After changing one section, check related sections and files for descriptions of the old behavior.

## 7. Chinese

Chinese has its own failure modes; do not import English rules wholesale. The examples below are given in English translation of the Chinese structures so you can recognize them in prose and diagnose them when editing Chinese.

| Pattern | Before (Chinese structure in English translation) | Better (meaning rendered naturally) |
|---|---|---|
| Light verb plus nominalized verb (words meaning "carry out", "conduct", or "make" before a verbal noun) | Carry out an analysis of the data and make adjustments | Analyze the data and make adjustments |
| Long pre-noun modifier chain before the attributive particle | All the equipment that has been delivered but has not yet undergone acceptance inspection | All delivered equipment still awaiting acceptance inspection |
| Repeated possessive particle chains (equivalent to stacked "'s") | The company's products' market's feedback | Market feedback on the company's products |
| Overuse of the passive marker (equivalent to "by") | This problem was discovered by us during the testing phase | We found this problem during testing |
| Translation-ese scaffolding | For users, as a new feature, it makes exporting become easier | The new feature makes exporting easier for users |
| Official-document boilerplate | Based on comprehensive consideration of..., in order to further advance..., we hereby notify everyone of the relevant matters as follows | State the requirement, the deadline, and who must act, directly |
| Empty buzzword nouns and slogans | Empowerment, levers, breaking through silos, closed loops, knowledge precipitation, all-round coverage, dual leaps | State the specific action or result; if the source has none, keep the statement general |
| Stacking four-character set phrases | Efficient and convenient, safe and reliable, smart and precise (used in strings) | Keep only the claim the evidence supports, and state it concretely |

Chinese routinely omits a subject that context makes obvious—for example, a message literally reading "Tomorrow afternoon three o'clock meeting, remember bring laptop" naturally means "The meeting is at 3 p.m. tomorrow; remember to bring your laptop" without a stated subject on the second clause; restore the subject only when the referent is unclear. Established terms such as the standard accounting term translated as "net cash flow from operating activities" stay intact even though they are long. Do not convert full-width Chinese punctuation to half-width or impose English sentence rhythm.

## 8. English

- Em dashes, semicolons, and formal vocabulary are not defects on their own; an author who uses them on purpose keeps them.
- Watch for "not only… but also" and "it's not X, it's Y" used as rhythm rather than to correct a belief.
- Watch for participle tails that assert significance: "…, highlighting the importance of collaboration."
- Prefer the plain verb to "utilize", "facilitate", "leverage", unless the field uses the word with a specific meaning.

## Review discipline

For each change, be able to name the reader cost it removes. A recognized phrase is not by itself a defect. Do not count punctuation, enforce word lists, guess at authorship, or make every passage shorter. If a change loses precision, voice, or needed context, revert it.
