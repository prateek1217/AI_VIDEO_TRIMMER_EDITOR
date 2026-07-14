# Prompt → Edit Pipeline

This walks one real request end-to-end. Source video: 10s clip of a girl
speaking ("Um … happy life … um."), already ingested into a 9-segment table.

**User message:** `remove all silences , "Um", "um", "um."`

---

## Stage 0 — Ingestion (already done, once per upload)

`POST /api/upload` → Go saves the file, spawns an ingest job on the Python
worker. The worker builds the **Segment Table**:

| ID | Time | Transcript | Flags |
|---|---|---|---|
| seg_000 | 0.0–0.8 | *(silence)* | silence |
| seg_001 | 0.8–1.8 | Um | filler: Um |
| seg_002 | 1.8–3.7 | *(silence)* | silence |
| seg_003 | 3.7–4.3 | happy | — |
| seg_004 | 4.3–5.8 | life | — |
| seg_005 | 5.8–6.2 | Um | filler: Um |
| seg_006 | 6.2–7.9 | Um | silence, filler: Um |
| seg_007 | 7.9–8.3 | um. | filler: um. |
| seg_008 | 8.3–10.0 | *(silence)* | silence |

(Every segment also carries a visual caption, activity + tags, scene type and
an energy score — not shown here.)

## Stage 1 — Classify (LLM call #1)

`POST /api/chat` → the classifier decides *question vs edit task*.

> "remove all silences, Um…" → **task** (edit request)

("What is the girl doing at 5 seconds?" would go to the Q&A agent instead and
stop here.)

## Stage 2 — Intent parsing (LLM call #2)

The message + a fixed system prompt → **EditPlan JSON**:

```json
{
  "clauses": [
    {"op": "REMOVE", "modality": "silence", "description": "All silent pauses"},
    {"op": "REMOVE", "modality": "filler",  "description": "Um/Uh sounds"}
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "", "pacing": "", "ranking": "",
    "reorder_for_story": false, "cut_on_beat": false
  },
  "clarification_needed": false
}
```

If the request were ambiguous ("trim it a bit?"), the parser sets
`clarification_needed` and the user gets a question back instead of an edit.

## Stage 3 — Router resolution

Each clause is dispatched to its modality resolver against the table
(minus any segments excluded by earlier turns):

- `REMOVE silence` → flag filter → matches seg_000, 002, 008 *(+ any others flagged)*
- `REMOVE filler` → flag filter → matches seg_001, 005, 006, 007

No LLM needed for these two. A clause like *"remove the part where she looks
out the window"* would instead send the captions to the LLM
(`visual_semantic`) which returns matching IDs.

**Combine:** kept = all − removed = `{seg_003 "happy", seg_004 "life"}`.

## Stage 4 — Global constraints (none active here)

Applied in this order when present:

1. **Duration budget** — explicit ("under 30 seconds") or implied by style
   (tiktok/reels 45s, trailer 40s, highlight 75s): highest-ranked segments
   kept until the budget is filled.
2. **Adaptive rank select** — "keep only the important parts" with no
   duration: keeps segments scoring above the mean.
3. **Story reorder** — hook (best clip) first, payoff (second-best) last,
   middle chronological.
4. **Fast pacing** — clips capped at 4s.
5. **Beat snap** — cut edges snapped to the nearest detected audio beat
   (±0.35s), clamped so clips never overlap their chronological neighbours.

## Stage 5 — EDL + render

Kept segments are merged into contiguous clips → the **EDL**:

```json
[{"start": 3.7, "end": 5.8}]
```

Sent to the Python worker → one ffmpeg `filter_complex` (trim + concat per
clip, plus a centered 9:16 crop when the style is tiktok/reels) → output MP4.

## Stage 6 — Reply + session update

> **"Done - removed 5 segment(s) matching "All silent pauses"; removed 3
> segment(s) matching "Um/Uh sounds". Kept ~2.1s across 1 clip(s)."**

The removed IDs join the session's cumulative exclusion set, so the *next*
prompt edits this result, not the original. The UI can restore any excluded
segment, which re-renders from the updated set.

---

## LLM calls per edit request (typical)

| Call | Purpose | Fallback if no API key |
|---|---|---|
| 1 | classify question/task | keyword rules |
| 2 | message → EditPlan | keyword-based mock parser |
| +1 per semantic clause | transcript/visual matching → IDs | substring matching |

Flag/tag/rank clauses cost **zero** LLM calls — deterministic filters.
