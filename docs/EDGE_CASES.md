# Edge Cases & Failure Handling

Every case below is handled in code; the first three were discovered on real
uploads during development and fixed at the perception layer.

## Perception edge cases (segment table quality)

### 1. Speech inside a mostly-silent segment
**Symptom:** "remove all silences" deleted the word *"life"*.
**Cause:** a segment was flagged silent when an ffmpeg silence interval
covered ≥60% of it — even if a real word sat inside (short word + long pause).
**Fix:** a segment containing any transcribed word is **never** flagged
`silence`. Word evidence vetoes the volume heuristic
(`segment_builder.py`).

### 2. Music-only video (no speech anywhere)
**Symptom:** a monkey-dancing clip with loud background music had **every**
segment flagged `silence`.
**Cause:** the "no words in this segment ⇒ pause" heuristic assumed the video
has speech; with zero words anywhere, everything matched.
**Fix:** the word-gap rule only activates when ASR found ≥1 word in the whole
video. Music-only clips now rely purely on ffmpeg's actual volume measurement.

### 3. Punctuation in filler words
**Symptom:** a segment transcribed as `um.` kept its content when "remove
filler words" ran — `"um."` ≠ `"um"`.
**Fix:** tokens are lowercased and stripped of punctuation before matching
the filler list.

### 4. No transcript available (silent video / ASR unconfigured / ASR error)
Transcripts are **never fabricated** — a fake transcript would ground semantic
edits in dialogue that was never said. The table records `asr_mock: true` and
every chat reply carries an *ingestion notice* ("edits and answers rely
entirely on visual analysis"). Speech-based prompts then degrade honestly
instead of confidently hallucinating.

### 5. Vision model unavailable
Deterministic position-based mock captions (intro/body/outro) keep the
pipeline exercisable; `vision_mock: true` + a notice tell the user visual
content is not grounded in the real footage.

## Intent / prompt edge cases

### 6. Ambiguous prompts
"Can you trim it a bit?" → the intent parser sets `clarification_needed` and
the user gets a question back ("How much shorter…?") instead of a guessed
edit.

### 7. Questions vs edit commands
"What is she doing at 5 seconds?" is classified as a **question** and routed
to Q&A over the segment table — it never mutates the video.

### 8. Style asks with no numbers
"Make it a TikTok" carries an implicit duration (45s) and aspect (9:16) —
the parser doesn't nag the user for numbers they didn't think about.

### 9. Rank-only prompts with no duration
"Keep only the important parts" has no explicit budget. Adaptive selection
keeps segments scoring above the mean — guaranteed to actually trim something
(the max is always ≥ mean) instead of silently keeping everything.

### 10. Compound prompts
"Remove filler AND keep only the best parts" produces multiple clauses; each
resolves independently, then KEEP/REMOVE sets combine (REMOVE wins over KEEP).

### 11. No text-LLM key at all
Classify + intent parsing fall back to a keyword-based mock compiler;
semantic matching falls back to substring matching. Every reply then carries
a *mock notice* so rule-based output is never mistaken for model output.

## Edit-result edge cases

### 12. Edit matches nothing / would empty the video
Zero-clip results return a warning reply ("I couldn't produce a valid edit:
…") — the previous output is untouched, and nothing renders.

### 13. Restore that would empty the video
`422` with an explanatory error; the exclusion set is not modified.

### 14. Conflicting turn history
Exclusions are cumulative across turns and re-derived from *kept* IDs each
turn, so a later prompt can't accidentally resurrect content an earlier
REMOVE deliberately cut.

### 15. Aspect ratio across restores
A 9:16 TikTok edit followed by "restore segment 3" re-renders **still 9:16**
(the session remembers `LastAspect`) instead of silently reverting to the
source aspect.

### 16. Already-portrait sources
The 9:16 crop is bidirectional (`min()` on both axes) — a vertical source is
not distorted or double-cropped.

### 17. Beat snapping near clip boundaries
Snapped edges are clamped to midpoints between **chronological** neighbours,
so beat-synced cuts can never overlap an adjacent clip or invert a clip's
start/end — even after story reordering shuffles playback order.

### 18. Story reorder degenerate cases
≤2 clips or all-zero scores → reorder is a no-op (nothing meaningful to
reorder). Ties break deterministically (score desc, then chronological), so
the same prompt renders the same video every run.

## Infrastructure failures

| Failure | Handling |
|---|---|
| Python worker down | ingest marked `error`, chat blocked with clear status |
| ffmpeg render failure | 500 with stderr detail, session state unchanged |
| Ingest still running | chat returns 409 "video still processing" |
| Unknown session/turn | 404 |
| LLM API timeout/error | falls back to mock path + mock notice, never 500s the whole request |
