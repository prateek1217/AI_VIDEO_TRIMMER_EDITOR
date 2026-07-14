# Sample Outputs — 24 Prompts Across All Categories

> Run against real uploads. For each prompt: the parsed intent, the system
> reply, and the resulting cut. Videos referenced live in `outputs/`.
> **Status legend:** ✅ verified live · ⏳ pending run

Test videos:
- **V1 — talking-head**: 10s girl speaking ("Um … happy life … um."), speech + pauses
- **V2 — music clip**: 10s monkey dancing to background music, no speech

| # | Category (task.txt) | Prompt | Video | Status |
|---|---|---|---|---|
| 1 | Basic edits | Remove pauses and silences. | V1 | ⏳ |
| 2 | Basic edits | Remove filler words (um, uh, hmm). | V1 | ⏳ |
| 3 | Basic edits | Remove dead time between clips. | V1 | ⏳ |
| 4 | Scene-based | Remove the intro. | V1 | ⏳ |
| 5 | Scene-based | Keep only outdoor scenes. | V2 | ⏳ |
| 6 | Scene-based | Remove everything before the monkey enters the frame. | V2 | ⏳ |
| 7 | Person/object | Keep only the shots where the macaw is visible. | V2 | ⏳ |
| 8 | Person/object | Remove all shots with the window visible. | V1 | ⏳ |
| 9 | Emotion/action | Keep only the parts where the monkey is dancing or jumping. | V2 | ⏳ |
| 10 | Emotion/action | Remove clips where nobody is speaking. | V1 | ⏳ |
| 11 | Emotion/action | Keep only close-up reactions. | V1 | ⏳ |
| 12 | Speech/content | Remove every time she says "um". | V1 | ⏳ |
| 13 | Speech/content | Keep only the part where she talks about a happy life. | V1 | ⏳ |
| 14 | Cinematic | Cut on every beat. | V2 | ⏳ |
| 15 | Cinematic | Trim for fast pacing. | V2 | ⏳ |
| 16 | Cinematic | Make it suitable for TikTok. | V2 | ⏳ |
| 17 | Cinematic | Create a trailer-style cut. | V2 | ⏳ |
| 18 | Cinematic | Create a highlight reel. | V2 | ⏳ |
| 19 | Storytelling | Keep only the best moments. | V2 | ⏳ |
| 20 | Storytelling | Build a story with a beginning, middle, and end. | V2 | ⏳ |
| 21 | Storytelling | Start with the strongest hook. | V2 | ⏳ |
| 22 | Intelligent | Make this under 5 seconds. | V1 | ⏳ |
| 23 | Intelligent | Keep only the important parts. | V1 | ⏳ |
| 24 | Intelligent | Make it more engaging. | V2 | ⏳ |

---

## Per-prompt detail template

### 1. "Remove pauses and silences." (V1)

**Parsed intent:**
```json
{"clauses": [{"op": "REMOVE", "modality": "silence", "description": "..."}]}
```
**Reply:** _(captured live)_
**Result:** removed segs …, kept ~…s across … clip(s) → `outputs/…mp4`
**Notes:** _(warnings / observations)_

_(repeat per prompt during the live verification run)_
