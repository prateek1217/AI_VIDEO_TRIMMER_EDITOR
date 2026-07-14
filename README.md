<img width="13508" height="8888" alt="agent-pipeline-diagram-4k" src="https://github.com/user-attachments/assets/480ff78e-f64c-45aa-8f34-409683b22dbb" />


# Personalised AI Video Editor Trim Engine



## Segments Trimming timeline 
### Trim by timestamps or transcript or visuals 

<img width="851" height="418" alt="image" src="https://github.com/user-attachments/assets/6583b5f0-fed0-4fe2-bdde-ca2275830afa" />

## Working 
<img width="959" height="478" alt="image" src="https://github.com/user-attachments/assets/7a522226-450e-4cf3-8019-c1abe244cba2" />


Natural-language video trimming — "talk to a human editor"
**Deliverable docs:**
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — how prompts are interpreted (+ full agent workflow diagram)
- [docs/PIPELINE.md](docs/PIPELINE.md) — one real prompt walked end-to-end
- [docs/EDGE_CASES.md](docs/EDGE_CASES.md) — edge cases & failure handling
- [docs/SAMPLE_OUTPUTS.md](docs/SAMPLE_OUTPUTS.md) — 24 sample prompts across all categories

## Prerequisites

| Requirement | Version / note |
|---|---|
| Go | 1.22+ (`go` on PATH) |
| Python | 3.10+ with a venv at `worker-python/.venv` |
| Node.js | 18+ (for the React UI) |
| ffmpeg / ffprobe | on PATH (`run-worker.bat` also appends the winget install dir) |
| NVIDIA API keys | optional — see below |

## Setup

1. **Configure `.env`** at the repo root (already present). Three
   independent capabilities; leave any key blank to run that part in an
   honest mock mode:
   - `NVIDIA_TEXT_API_KEY` — intent parsing / classification / semantic matching / Q&A
   - `NVIDIA_VISION_API_KEY` — per-segment visual captions + activity + tags
   - `NVIDIA_ASR_API_KEY` + `NVIDIA_ASR_FUNCTION_ID` — speech transcript (gRPC/NVCF)

2. **Python worker deps** (first time only):
   ```
   cd worker-python
   python -m venv .venv
   .venv\Scripts\activate
   pip install -r requirements.txt
   ```

3. **Frontend deps** (first time only): `cd frontend && npm install`

## Run (three terminals, or double-click the .bat files)

| Terminal | Command | Serves |
|---|---|---|
| 1 | `run-worker.bat` | Python media worker on `127.0.0.1:8001` |
| 2 | `run-backend.bat` | Go API server on `:8000` |
| 3 | `run-frontend.bat` | React UI (Vite dev server, URL printed) |

## 60-second quickstart

1. Open the frontend URL, upload a short MP4.
2. Wait for ingestion (segment table is built once: transcript + visuals + audio analysis).
3. Click **"View extracted data"** to inspect exactly what the system perceived.
4. Type an edit: `remove all silences and filler words` → a trimmed video renders inline.
5. Keep chatting — edits are cumulative (`now make it under 5 seconds`), and
   any trimmed segment can be **restored** from the data view.
6. Ask questions too: `what is happening in this video?` answers without editing.

## Repo layout

```
backend-go/       Go API server: sessions, classify → intent → router → orchestration
  internal/
    api/          HTTP handlers (upload, chat, restore, video serving)
    classify/     question vs edit-task classification
    intent/       prompt → EditPlan compiler (LLM + mock fallback)
    router/       EditPlan → segment resolution → EDL (8 modalities + global constraints)
    session/      per-upload state, cumulative exclusions, history
    mediaclient/  HTTP client for the Python worker
worker-python/    FastAPI media worker
  app/
    segment_builder.py   builds the per-video segment table (runs once)
    ingestion/           audio.py (ffmpeg/numpy), asr.py, vision.py, scenes.py
    render.py            EDL → ffmpeg trim/concat (+ 9:16 crop for TikTok/Reels)
frontend/         React chat + upload + segment-inspector UI
uploads/ outputs/ media storage
task.txt          the assignment brief
```

## What it supports (task.txt coverage)

Basic edits (silence/filler/dead-time), scene-based trims, person/object/
activity-based edits (vision captions + tags), speech/content edits
(transcript semantics), cinematic (beat-synced cuts, fast pacing, TikTok/
Reels 9:16 + implicit durations, trailer/highlight), storytelling
(hook-first/payoff-last reorder, best-moments ranking), and intelligent
understanding ("make it shorter", "under 30 seconds", "more engaging").
All via one intent → modality pipeline — no per-feature handlers.
