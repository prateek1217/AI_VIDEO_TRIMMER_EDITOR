# Sample Outputs - Personalized AI Trim Engine

Generated against a fixed 116s mock segment table (23 segments) covering every task.txt category, running the exact intent-parse -> router-resolve code paths used by the live server. No NVIDIA_TEXT_API_KEY is configured in this run, so every prompt goes through the deterministic mock fallback (`intent.mockParse` + `router.mockSemanticMatch`) - the same fallback the live server uses until real keys are added.

---

## 1. "Remove pauses and silences."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "silence",
      "description": "silence and pauses",
      "structured_filters": null,
      "confidence": 0.9
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 2 segment(s) matching "silence and pauses"

**EDL:** [0.0-4.0] [7.0-105.0] [109.0-116.0]

**Kept:** 109.0s / 116s

---

## 2. "Remove filler words."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "filler",
      "description": "filler words",
      "structured_filters": null,
      "confidence": 0.9
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "filler words"

**EDL:** [0.0-7.0] [11.0-116.0]

**Kept:** 112.0s / 116s

---

## 3. "Remove retakes and mistakes."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove retakes and mistakes.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** (no clause explanations - constraint-only plan)

**EDL:** [0.0-116.0]

**Kept:** 116.0s / 116s

**Warnings:** no segments matched: "Remove retakes and mistakes." (transcript_semantic)

---

## 4. "Remove dead time between clips."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "silence",
      "description": "silence and pauses",
      "structured_filters": null,
      "confidence": 0.9
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 2 segment(s) matching "silence and pauses"

**EDL:** [0.0-4.0] [7.0-105.0] [109.0-116.0]

**Kept:** 109.0s / 116s

---

## 5. "Keep only the final take."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "transcript_semantic",
      "description": "Keep only the final take.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 1 segment(s) matching "Keep only the final take."

**EDL:** [11.0-13.0]

**Kept:** 2.0s / 116s

---

## 6. "Remove the part where I'm laughing."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove the part where I'm laughing.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 2 segment(s) matching "Remove the part where I'm laughing."

**EDL:** [0.0-11.0] [13.0-41.0] [45.0-116.0]

**Kept:** 110.0s / 116s

---

## 7. "Remove the intro."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove the intro.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove the intro."

**EDL:** [4.0-116.0]

**Kept:** 112.0s / 116s

---

## 8. "Remove the outro."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove the outro.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove the outro."

**EDL:** [0.0-109.0]

**Kept:** 109.0s / 116s

---

## 9. "Remove all B-roll."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove all B-roll.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove all B-roll."

**EDL:** [0.0-29.0] [37.0-116.0]

**Kept:** 108.0s / 116s

---

## 10. "Keep only the interview."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "transcript_semantic",
      "description": "Keep only the interview.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 3 segment(s) matching "Keep only the interview."

**EDL:** [13.0-25.0] [65.0-75.0]

**Kept:** 22.0s / 116s

---

## 11. "Remove the coffee-making shots."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove the coffee-making shots.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove the coffee-making shots."

**EDL:** [0.0-29.0] [37.0-116.0]

**Kept:** 108.0s / 116s

---

## 12. "Keep only outdoor scenes."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "visual_semantic",
      "description": "Keep only outdoor scenes.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 1 segment(s) matching "Keep only outdoor scenes."

**EDL:** [49.0-54.0]

**Kept:** 5.0s / 116s

---

## 13. "Remove all scenes inside the office."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove all scenes inside the office.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 4 segment(s) matching "Remove all scenes inside the office."

**EDL:** [0.0-7.0] [11.0-37.0] [41.0-54.0] [61.0-83.0] [89.0-116.0]

**Kept:** 95.0s / 116s

---

## 14. "Remove all scenes with my laptop visible."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove all scenes with my laptop visible.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 4 segment(s) matching "Remove all scenes with my laptop visible."

**EDL:** [0.0-7.0] [11.0-25.0] [29.0-37.0] [41.0-83.0] [89.0-116.0]

**Kept:** 98.0s / 116s

---

## 15. "Remove every shot where Person A appears."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove every shot where Person A appears.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 13 segment(s) matching "Remove every shot where Person A appears."

**EDL:** [13.0-25.0] [29.0-37.0] [45.0-49.0] [65.0-83.0] [89.0-95.0] [99.0-109.0]

**Kept:** 58.0s / 116s

---

## 16. "Keep only the shots where I'm speaking."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "visual_semantic",
      "description": "Keep only the shots where I'm speaking.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 3 segment(s) matching "Keep only the shots where I'm speaking."

**EDL:** [4.0-7.0] [89.0-95.0] [99.0-105.0]

**Kept:** 15.0s / 116s

---

## 17. "Remove scenes with my phone in hand."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove scenes with my phone in hand.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 4 segment(s) matching "Remove scenes with my phone in hand."

**EDL:** [0.0-7.0] [11.0-37.0] [41.0-61.0] [65.0-83.0] [89.0-116.0]

**Kept:** 98.0s / 116s

---

## 18. "Keep only shots with the product visible."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "visual_semantic",
      "description": "Keep only shots with the product visible.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 5 segment(s) matching "Keep only shots with the product visible."

**EDL:** [7.0-11.0] [13.0-25.0] [37.0-41.0] [83.0-89.0] [99.0-105.0]

**Kept:** 32.0s / 116s

---

## 19. "Remove all shots with the whiteboard."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove all shots with the whiteboard.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 4 segment(s) matching "Remove all shots with the whiteboard."

**EDL:** [0.0-7.0] [11.0-37.0] [41.0-54.0] [61.0-83.0] [89.0-116.0]

**Kept:** 95.0s / 116s

---

## 20. "Keep the funniest moments."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "rank",
      "description": "Keep the funniest moments.",
      "structured_filters": null,
      "confidence": 0.6
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "funniest",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** (no clause explanations - constraint-only plan)

**EDL:** [0.0-116.0]

**Kept:** 116.0s / 116s

---

## 21. "Remove all laughing."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove all laughing.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 2 segment(s) matching "Remove all laughing."

**EDL:** [0.0-11.0] [13.0-41.0] [45.0-116.0]

**Kept:** 110.0s / 116s

---

## 22. "Keep only emotional moments."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "transcript_semantic",
      "description": "Keep only emotional moments.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 1 segment(s) matching "Keep only emotional moments."

**EDL:** [89.0-95.0]

**Kept:** 6.0s / 116s

---

## 23. "Keep moments where people are clapping."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "visual_semantic",
      "description": "Keep moments where people are clapping.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 2 segment(s) matching "Keep moments where people are clapping."

**EDL:** [13.0-25.0] [45.0-49.0]

**Kept:** 16.0s / 116s

---

## 24. "Remove all walking shots."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Remove all walking shots.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 2 segment(s) matching "Remove all walking shots."

**EDL:** [0.0-25.0] [29.0-49.0] [54.0-116.0]

**Kept:** 107.0s / 116s

---

## 25. "Keep only close-up reactions."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "visual_semantic",
      "description": "Keep only close-up reactions.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 2 segment(s) matching "Keep only close-up reactions."

**EDL:** [95.0-105.0]

**Kept:** 10.0s / 116s

---

## 26. "Remove every time I mention pricing."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove every time I mention pricing.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 5 segment(s) matching "Remove every time I mention pricing."

**EDL:** [4.0-37.0] [45.0-105.0]

**Kept:** 93.0s / 116s

---

## 27. "Keep only product-related discussion."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "visual_semantic",
      "description": "Keep only product-related discussion.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** kept 5 segment(s) matching "Keep only product-related discussion."

**EDL:** [7.0-11.0] [13.0-25.0] [79.0-89.0] [99.0-105.0]

**Kept:** 32.0s / 116s

---

## 28. "Remove sponsor mentions."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove sponsor mentions.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove sponsor mentions."

**EDL:** [0.0-75.0] [79.0-116.0]

**Kept:** 112.0s / 116s

---

## 29. "Remove repeated sentences."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove repeated sentences.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove repeated sentences."

**EDL:** [0.0-83.0] [89.0-116.0]

**Kept:** 110.0s / 116s

---

## 30. "Keep only questions."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "transcript_semantic",
      "description": "Keep only questions.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** (no clause explanations - constraint-only plan)

**EDL:** *(empty - refused rather than render nothing)*

**Kept:** 0.0s / 116s

**Warnings:** no segments matched: "Keep only questions." (transcript_semantic); resulting edit is empty - refusing to render; try a less restrictive request

---

## 31. "Remove off-topic conversations."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Remove off-topic conversations.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Remove off-topic conversations."

**EDL:** [0.0-79.0] [83.0-116.0]

**Kept:** 112.0s / 116s

---

## 32. "Make it shorter."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Make it shorter.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** (no clause explanations - constraint-only plan)

**EDL:** [0.0-116.0]

**Kept:** 116.0s / 116s

**Warnings:** no segments matched: "Make it shorter." (transcript_semantic)

---

## 33. "Make this under 30 seconds."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Make this under 30 seconds.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": 30,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 3 segment(s) matching "Make this under 30 seconds."; trimmed to target duration ~30s

**EDL:** [0.0-37.0]

**Kept:** 37.0s / 116s

---

## 34. "Create a 60-second version."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Create a 60-second version.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": 60,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** trimmed to target duration ~60s

**EDL:** [0.0-61.0]

**Kept:** 61.0s / 116s

**Warnings:** no segments matched: "Create a 60-second version." (transcript_semantic)

---

## 35. "Make it more engaging."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "rank",
      "description": "Make it more engaging.",
      "structured_filters": null,
      "confidence": 0.6
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "engaging",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** (no clause explanations - constraint-only plan)

**EDL:** [0.0-116.0]

**Kept:** 116.0s / 116s

---

## 36. "Remove boring moments."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "KEEP",
      "modality": "rank",
      "description": "Remove boring moments.",
      "structured_filters": null,
      "confidence": 0.6
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "engaging",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** (no clause explanations - constraint-only plan)

**EDL:** [0.0-116.0]

**Kept:** 116.0s / 116s

---

## 37. "Focus on the product."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Focus on the product.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 4 segment(s) matching "Focus on the product."

**EDL:** [0.0-7.0] [11.0-13.0] [25.0-83.0] [89.0-99.0] [105.0-116.0]

**Kept:** 88.0s / 116s

---

## 38. "Make this suitable for social media."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Make this suitable for social media.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 3 segment(s) matching "Make this suitable for social media."

**EDL:** [0.0-54.0] [61.0-65.0] [69.0-75.0] [79.0-116.0]

**Kept:** 101.0s / 116s

---

## 39. "Cut anything where someone is checking their phone instead of paying attention."

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "visual_semantic",
      "description": "Cut anything where someone is checking their phone instead of paying attention.",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": false,
  "clarification_question": ""
}
```

**Explanation:** removed 1 segment(s) matching "Cut anything where someone is checking their phone instead of paying attention."

**EDL:** [0.0-61.0] [65.0-116.0]

**Kept:** 112.0s / 116s

---

## 40. "Ok"

**Edit plan** (mock=true):
```json
{
  "clauses": [
    {
      "op": "REMOVE",
      "modality": "transcript_semantic",
      "description": "Ok",
      "structured_filters": null,
      "confidence": 0.5
    }
  ],
  "global_constraints": {
    "target_duration_seconds": null,
    "style": "",
    "pacing": "",
    "ranking": "",
    "reorder_for_story": false
  },
  "clarification_needed": true,
  "clarification_question": "Could you say a bit more about what to keep or remove? (mock text model - add NVIDIA_TEXT_API_KEY for full understanding)"
}
```

**Result:** clarification requested - "Could you say a bit more about what to keep or remove? (mock text model - add NVIDIA_TEXT_API_KEY for full understanding)"

---

