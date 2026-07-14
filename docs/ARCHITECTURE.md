# Architecture — Personalised AI Trim Engine

Two services + one UI:

| Component | Tech | Responsibility |
|---|---|---|
| **Frontend** | React (Vite) | Upload, chat, segment-table inspector, video preview |
| **Go backend** (`:8000`) | Go stdlib HTTP | Sessions, prompt understanding (classify → intent → router), orchestration |
| **Python media worker** (`:8001`) | FastAPI | Perception (ffmpeg + ASR + vision) and rendering (ffmpeg) |

Models (all NVIDIA-hosted, each independently optional — mock fallback when key missing):
- **Text LLM** — `llama-3.3-nemotron-super-49b` (classify, intent parsing, semantic matching, Q&A)
- **Vision** — `llama-3.1-nemotron-nano-vl-8b` (per-segment captions, activity, tags)
- **ASR** — `nemotron-asr-streaming` via gRPC/NVCF (word-level transcript)

---

## Full agent workflow diagram

```mermaid
flowchart TD
    subgraph INGEST["1 — Ingestion (once per upload)"]
        A[Client uploads video] --> B[Go backend saves file,<br/>creates session]
        B --> C[Python media worker]
        C --> D[ffmpeg: extract audio<br/>as 16kHz WAV]
        D --> E[ASR agent<br/>nemotron-asr-streaming<br/>→ words + timestamps]
        C --> F[ffmpeg signal analysis<br/>→ silence intervals, beats,<br/>energy, scene cuts, duration]
        C --> G[Vision agent<br/>1 frame per segment<br/>→ caption + activity + tags]
        E --> H[(Segment Table<br/>per-segment: transcript, flags,<br/>captions, tags, energy)]
        F --> H
        G --> H
    end

    subgraph CHAT["2 — Chat (every message)"]
        I[Client sends message] --> J{Classifier agent:<br/>question or edit task?}
        J -- question --> K[Q&A agent<br/>answers from Segment Table]
        K --> L[Reply to client]
        J -- edit task --> M[Intent Parser agent<br/>message → EditPlan JSON<br/>clauses + global constraints]
        M -- ambiguous --> N[Ask clarification question]
        M -- clear --> O{Router: dispatch each<br/>clause by modality}
    end

    subgraph ROUTE["3 — Modality resolution"]
        O --> P1[silence flag filter]
        O --> P2[filler flag filter]
        O --> P3[scene_type / visual_tag<br/>exact filters]
        O --> P4[transcript_semantic agent<br/>LLM reads transcript → IDs]
        O --> P5[visual_semantic agent<br/>LLM reads captions → IDs]
        O --> P6[rank: energy scores<br/>+ duration budget]
    end

    subgraph FINAL["4 — Finalize + render"]
        P1 & P2 & P3 & P4 & P5 & P6 --> Q[Combine KEEP/REMOVE sets<br/>+ prior turns' exclusions]
        Q --> R[Global constraints:<br/>duration cap, story reorder,<br/>fast pacing, beat snap]
        R --> S[EDL: ordered clip list]
        S --> T[Python worker: ffmpeg<br/>trim + concat<br/>+ 9:16 crop if TikTok/Reels]
        T --> U[Output video + reply<br/>+ warnings to client]
    end
```

---

## Simplified flow (one-liner version)

```
Client uploads video
  → ffmpeg converts to WAV
  → ASR agent (words) + ffmpeg analysis (silence/beats/energy/scenes) + Vision agent (captions/tags)
  → Segment Table (built ONCE per video)

Client sends a message
  → Classifier agent: question or edit task?
      question → Q&A agent answers from the table
      task     → Intent Parser agent → EditPlan (clauses + constraints)
                 → Router dispatches each clause to its modality resolver
                 → global constraints (duration / reorder / pacing / beat-snap)
                 → EDL → ffmpeg render → trimmed video
```

## How prompts are interpreted (the core design)

The system is **not** a list of per-feature handlers. Every prompt is compiled
into an `EditPlan`: a set of KEEP/REMOVE **clauses**, each tagged with one of a
**fixed set of 8 modalities**, plus optional **global constraints**.

```json
{
  "clauses": [
    {"op": "REMOVE", "modality": "silence",  "description": "All silent pauses"},
    {"op": "REMOVE", "modality": "filler",   "description": "Um/Uh sounds"}
  ],
  "global_constraints": {
    "target_duration_seconds": 30,
    "style": "tiktok",          // implies 45s default + 9:16 crop
    "pacing": "fast",           // caps clip length, snaps to beats
    "ranking": "energy",
    "reorder_for_story": false, // hook-first / payoff-last reorder
    "cut_on_beat": false        // snap cut edges to detected beats
  }
}
```

### The 8 modalities

| Modality | Checks | Resolver | Example prompt |
|---|---|---|---|
| `silence` | `is_silence` flag | deterministic | "remove pauses" |
| `filler` | `filler_words` flag | deterministic | "remove the ums" |
| `speaker` | `speaker` column | deterministic | "keep only me speaking" |
| `scene_type` | `scene_type` column | deterministic | "keep outdoor scenes" |
| `visual_tag` | `visual_tags` list | deterministic | "remove laptop shots" |
| `transcript_semantic` | transcript text | **LLM picks IDs** | "remove pricing mentions" |
| `visual_semantic` | captions + tags | **LLM picks IDs** | "remove the dancing parts" |
| `rank` | `energy_score` | deterministic | "keep the best moments" |

A new phrasing never needs a new handler — the intent parser just has to map it
onto one of these. That is what makes the engine generalize ("ChatGPT of video
trimming", not a trim tool with 40 features).

### Who generates what (perception layer)

| Signal | Generated by | AI? |
|---|---|---|
| Transcript (words + timestamps) | ASR model | yes |
| Visual caption / activity / tags | Vision model | yes |
| `silence` flag | ffmpeg `silencedetect` (−30dB / 0.4s) + "no words" rule | no |
| `filler` flag | word-list lookup on ASR words (um/uh/hmm/…) | no |
| `scene_type` | derived from vision tags (outdoor > office > indoor) | no |
| `energy_score` | numpy RMS of segment audio | no |
| `beats` | energy-envelope peak picking | no |
| Segment boundaries | scene cuts + silence edges merged | no |

Deterministic flags carry **signal facts the LLM cannot see** (loudness,
timing); LLM modalities handle **meaning**. The two never fight: flags decide
"is it quiet", the LLM decides "is it boring".

### Session model (multi-turn editing)

Edits are **cumulative**: each turn's removals are stored as an exclusion set
(`ExcludedSegmentIDs`) and every later prompt resolves on top of them — turn 2's
"remove the laughing" builds on whatever turn 1 already cut. Individual
segments can be **restored** from the UI; a restore re-renders with the
remaining exclusions and keeps the last style aspect (a TikTok 9:16 edit stays
9:16 after a restore).

### Honesty guarantees

- No fabricated transcripts: if ASR finds no speech, the table says so
  (`asr_mock`) and the reply carries an *ingestion notice* instead of guessing.
- Mock fallbacks at every model call (classify / intent / vision / semantic
  match) so the whole pipeline runs with zero API keys — replies are flagged
  with a *mock notice* so rule-based output is never mistaken for model output.
