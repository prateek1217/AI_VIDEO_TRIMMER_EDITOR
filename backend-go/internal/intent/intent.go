// Package intent compiles a natural-language trim request into a structured
// EditPlan: a small, fixed DSL (KEEP/REMOVE clauses tagged with a modality,
// plus global constraints) that the router resolves against the segment
// table. This is the seam that lets the system generalize to prompts nobody
// wrote a handler for - the LLM does the mapping from free text to the DSL,
// not a table of recognized phrases.
package intent

import (
	"encoding/json"
	"log"
	"regexp"
	"strconv"
	"strings"

	"trimengine/internal/llmclient"
	"trimengine/internal/model"
)

const systemPrompt = `You are the intent-compiler for an AI video trimming engine.
The user has ALREADY uploaded and fully analyzed exactly one video before this conversation started - a segment table (transcript, speakers, scenes, visual captions/tags per moment) already exists for it. NEVER ask the user to provide, specify, upload, or identify a source video; one is always already attached. Your only job is to decide which parts of that already-known video to keep or remove.

Convert the user's request into strict JSON matching this schema, and output ONLY the JSON, no prose, no markdown fences:

{
  "clauses": [
    {
      "op": "KEEP" | "REMOVE",
      "modality": "silence" | "filler" | "speaker" | "scene_type" | "visual_tag" | "transcript_semantic" | "visual_semantic" | "rank",
      "description": "short natural-language description of the target, used for semantic matching",
      "structured_filters": {"speaker": "me", "scene_type": "office", "occurrence": "first" | "last" | "nth", "occurrence_index": "2"},
      "confidence": 0.0-1.0
    }
  ],
  "global_constraints": {
    "target_duration_seconds": number or null,
    "style": "cinematic" | "vlog" | "reels" | "tiktok" | "trailer" | "highlight" | null,
    "pacing": "fast" | "slow" | null,
    "ranking": "funniest" | "best" | "important" | "engaging" | null,
    "reorder_for_story": true or false,
    "cut_on_beat": true or false
  },
  "clarification_needed": true or false,
  "clarification_question": "string or null"
}

Guidance:
- "silence"/"filler"/"speaker"/"scene_type" are structured/deterministic modalities - use them whenever the request maps directly onto them (e.g. "remove pauses" -> silence, "remove um/uh" -> filler).
- "transcript_semantic" is for anything resolved by reading what's said (topics, pricing mentions, questions, off-topic talk).
- "visual_semantic" is for anything resolved by looking at the footage that isn't a plain tag match (e.g. "coffee-making shots", "laughing", "walking").
- "rank" is ONLY for KEEP requests that ask to trim down to the subjectively-best material with no other way to identify it ("keep the funniest moments", "keep only the important parts") - put the ranking criterion in global_constraints.ranking AND add a "rank" clause with KEEP op. NEVER pair "rank" with REMOVE - a REMOVE+rank clause has no effect. For REMOVE-phrased subjective asks ("remove awkward moments", "remove boring moments", "remove dead time"), instead emit a REMOVE clause with "transcript_semantic" or "visual_semantic" (whichever the quality judgment depends on) and describe the target directly (e.g. "moments that feel awkward or low-energy") - the segment matcher can judge this the same way it judges any other descriptive target.
- If a request is only expressible with a duration/style constraint and no explicit removal ("make this under 30 seconds"), still emit at least one "rank" KEEP clause describing what to prioritize, plus the constraint.
- "style" values "trailer", "highlight", "tiktok", and "reels" already imply a sensible default length (a punchy short cut, a compressed highlight reel, a short vertical clip) if the user doesn't give a number - don't ask a clarifying question just to pin down duration for these.
- Set "reorder_for_story"=true when the request asks for a narrative arc rather than the footage's original order - "give this a beginning, middle, and end", "start with the strongest hook", "end with the biggest payoff", "make it feel like a trailer", "tell a story with this footage". This reorders which clip plays first/last; it does not by itself decide what to keep, so pair it with a "rank" clause (per the bullet above) whenever nothing else identifies what's worth keeping.
- Set "cut_on_beat"=true when the request asks for cuts to land on the music's rhythm - "cut on every beat", "sync the cuts to the beat", "make it beat-matched". Like reorder_for_story, this only affects where existing cut points fall, not what's kept - pair it with a "rank" clause when nothing else says what to keep.
- Retakes, false starts, mistakes, and repeated/duplicate lines are NOT a separate modality - compile them as a REMOVE "transcript_semantic" (or "visual_semantic" if the duplication is visual, e.g. redoing the same action) clause whose description explicitly says the target is earlier/worse duplicates of something said or shown again later (e.g. "earlier retakes or false starts - segments whose content is repeated more cleanly in a later segment"). The segment matcher sees every segment at once and can compare them against each other to find these.
- "Keep only the final take" (or "the best take") is the positive framing of the same idea: emit a KEEP clause (transcript_semantic/visual_semantic) describing the repeated content itself (not "the final take" literally, since the matcher needs to know what content to look for), with structured_filters.occurrence="last" (or "nth"/"first" as appropriate) so only one occurrence among the matches is kept.
- Ordinal/positional language ("the last attempt", "the first time", "the second shot") is NOT its own modality - pick whichever modality identifies the underlying content (usually visual_semantic or transcript_semantic), and set structured_filters.occurrence to "first"/"last"/"nth" (with occurrence_index for "nth"). This is resolved deterministically after matching, so you do not need to guess which specific moment it is. Do NOT use occurrence for range language like "everything before/after X" (see next bullet) - occurrence only ever selects a single moment.
- Relative-range language ("everything before I enter the frame", "remove everything after the intro", "cut everything until the interview starts") is a normal REMOVE/KEEP transcript_semantic/visual_semantic clause - just describe the boundary event clearly in the description (e.g. "everything before the moment I first appear on camera"). The segment matcher receives segments in chronological (video) order and will resolve "before/after" relative to wherever the boundary event occurs - you don't need special structured_filters for this.
- Prefer producing your best-guess clauses over asking for clarification - the request only needs to be resolvable, not perfectly unambiguous. Only set clarification_needed=true when the request gives no usable signal at all about what to keep or remove (e.g. a single vague word); even then, still return your best-guess clauses.
- Never invent a new modality name outside the fixed list above.`

func buildMessages(prompt string) []llmclient.Message {
	return []llmclient.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: prompt},
	}
}

var jsonBlockRe = regexp.MustCompile(`(?s)\{.*\}`)

func extractJSON(text string) string {
	match := jsonBlockRe.FindString(text)
	if match == "" {
		return text
	}
	return match
}

// Parse compiles a prompt into an EditPlan. If the text model isn't
// configured yet, it falls back to a deterministic keyword-based compiler
// covering the task's example categories, so the router/render pipeline is
// fully exercisable before a real key is added.
func Parse(client *llmclient.Client, prompt string) (model.EditPlan, bool, error) {
	if !client.Enabled() {
		return mockParse(prompt), true, nil
	}

	reply, err := client.Chat(buildMessages(prompt), 800)
	if err != nil {
		log.Printf("intent.Parse: NVIDIA API call failed, falling back to mock: %v", err)
		return mockParse(prompt), true, nil
	}

	var plan model.EditPlan
	if err := json.Unmarshal([]byte(extractJSON(reply)), &plan); err != nil {
		log.Printf("intent.Parse: could not parse model reply as JSON, falling back to mock: %v\nreply: %s", err, reply)
		return mockParse(prompt), true, nil
	}
	return plan, false, nil
}

var durationSecondsRe = regexp.MustCompile(`under (\d+)\s*seconds?`)
var durationSecondsVersionRe = regexp.MustCompile(`(\d+)[\s-]second`)
var durationMinutesRe = regexp.MustCompile(`(\d+)[\s-]minute`)

func detectDuration(lower string) *float64 {
	if m := durationSecondsRe.FindStringSubmatch(lower); m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		return &v
	}
	if m := durationSecondsVersionRe.FindStringSubmatch(lower); m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		return &v
	}
	if m := durationMinutesRe.FindStringSubmatch(lower); m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		v *= 60
		return &v
	}
	return nil
}

func detectStyle(lower string) string {
	switch {
	case strings.Contains(lower, "tiktok"):
		return "tiktok"
	case strings.Contains(lower, "reels") || strings.Contains(lower, "instagram"):
		return "reels"
	case strings.Contains(lower, "youtube") || strings.Contains(lower, "vlog"):
		return "vlog"
	case strings.Contains(lower, "trailer"):
		return "trailer"
	case strings.Contains(lower, "cinematic") || strings.Contains(lower, "match cut") || strings.Contains(lower, "tension"):
		return "cinematic"
	case strings.Contains(lower, "highlight"):
		return "highlight"
	}
	return ""
}

func detectRanking(lower string) string {
	switch {
	case strings.Contains(lower, "funniest") || strings.Contains(lower, "funny"):
		return "funniest"
	case strings.Contains(lower, "best") || strings.Contains(lower, "important"):
		return "best"
	case strings.Contains(lower, "engaging") || strings.Contains(lower, "boring"):
		return "engaging"
	}
	return ""
}

func detectCutOnBeat(lower string) bool {
	return strings.Contains(lower, "beat")
}

func detectReorderForStory(lower string) bool {
	if strings.Contains(lower, "hook") || strings.Contains(lower, "payoff") || strings.Contains(lower, "story arc") {
		return true
	}
	return strings.Contains(lower, "beginning") && strings.Contains(lower, "end")
}

var visualKeywords = []string{
	"shot", "shots", "scene", "scenes", "footage", "camera", "appears", "visible",
	"wearing", "outdoor", "indoor", "office", "laptop", "phone", "whiteboard",
	"laughing", "clapping", "walking", "b-roll", "broll", "close-up", "product",
}

func guessVisualModality(lower string) bool {
	for _, kw := range visualKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// mockParse is a small deterministic rule set, not a hardcoded feature list:
// it only decides (a) KEEP vs REMOVE and (b) which of the 8 fixed modalities
// applies, then hands the rest of the sentence through as a free-text
// description for the router's semantic resolution step. Unknown phrasings
// still produce a reasonable clause via the generic branch at the bottom.
func mockParse(prompt string) model.EditPlan {
	lower := strings.ToLower(prompt)
	op := model.OpRemove
	if strings.Contains(lower, "keep only") || strings.Contains(lower, "keep the") || strings.HasPrefix(lower, "keep ") {
		op = model.OpKeep
	}

	var clauses []model.Clause
	constraints := model.GlobalConstraints{
		TargetDurationSeconds: detectDuration(lower),
		Style:                 detectStyle(lower),
		Ranking:               detectRanking(lower),
		ReorderForStory:       detectReorderForStory(lower),
		CutOnBeat:             detectCutOnBeat(lower),
	}

	switch {
	case strings.Contains(lower, "silence") || strings.Contains(lower, "pause") || strings.Contains(lower, "dead time") || strings.Contains(lower, "dead air"):
		clauses = append(clauses, model.Clause{Op: model.OpRemove, Modality: model.ModalitySilence, Description: "silence and pauses", Confidence: 0.9})
	case strings.Contains(lower, "filler") || strings.Contains(lower, " um") || strings.Contains(lower, " uh") || strings.Contains(lower, "hmm"):
		clauses = append(clauses, model.Clause{Op: model.OpRemove, Modality: model.ModalityFiller, Description: "filler words", Confidence: 0.9})
	}

	// A rank clause is the only thing that ever narrows footage down to
	// "the best/most important/most engaging parts" - emit one whenever the
	// request carries a ranking or style signal, regardless of what other
	// clauses already matched (a compound ask like "remove filler and keep
	// only the best parts" still needs it even though a filler clause exists).
	if constraints.Ranking != "" || constraints.Style != "" {
		clauses = append(clauses, model.Clause{Op: model.OpKeep, Modality: model.ModalityRank, Description: prompt, Confidence: 0.6})
	}

	if len(clauses) == 0 {
		modality := model.ModalityTranscriptSemantic
		if guessVisualModality(lower) {
			modality = model.ModalityVisualSemantic
		}
		clauses = append(clauses, model.Clause{Op: op, Modality: modality, Description: prompt, Confidence: 0.5})
	}

	clarify := len(strings.Fields(prompt)) <= 2 && constraints.TargetDurationSeconds == nil && constraints.Ranking == "" && constraints.Style == ""
	var clarifyQ string
	if clarify {
		clarifyQ = "Could you say a bit more about what to keep or remove? (mock text model - add NVIDIA_TEXT_API_KEY for full understanding)"
	}

	return model.EditPlan{
		Clauses:               clauses,
		GlobalConstraints:     constraints,
		ClarificationNeeded:   clarify,
		ClarificationQuestion: clarifyQ,
	}
}
