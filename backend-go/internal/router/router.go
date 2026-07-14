// Package router resolves an EditPlan against a SegmentTable into a final
// Edit Decision List. Every clause is dispatched to ONE of a fixed set of
// resolution strategies keyed by its modality - never to a per-feature
// handler - which is what lets an unseen prompt still work as long as the
// intent parser mapped it onto one of these modalities.
package router

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"trimengine/internal/llmclient"
	"trimengine/internal/model"
)

// styleDefaultDurations gives certain style asks ("make this suitable for
// TikTok", "create a trailer-style cut") a sensible implicit length when the
// user gave no explicit target_duration_seconds - vlog/cinematic are left
// unset since real vlogs/cinematic edits vary too widely to guess.
var styleDefaultDurations = map[string]float64{
	"tiktok":    45,
	"reels":     45,
	"trailer":   40,
	"highlight": 75,
}

// fastPacingMaxClipSeconds caps any single clip's length when pacing=="fast"
// is requested - a real, visible effect a trim/concat-only engine can
// deliver (shorter average shot length), unlike literally adding more cuts
// to already-contiguous footage (which a re-concat would render identically).
const fastPacingMaxClipSeconds = 4.0

// beatSnapToleranceSeconds bounds how far a cut edge may move to land on a
// detected beat - kept close to detect_beats' own 0.25s minimum beat gap.
const beatSnapToleranceSeconds = 0.35

func styleDefaultDuration(style string) *float64 {
	v, ok := styleDefaultDurations[style]
	if !ok {
		return nil
	}
	d := v
	return &d
}

type clauseResult struct {
	clause     model.Clause
	matchedIDs map[string]bool
	scores     map[string]float64 // only populated for rank clauses
}

// Resolve resolves an EditPlan against a SegmentTable. excludedIDs holds
// segment IDs cumulatively trimmed by prior turns in the same session -
// they're treated as if they don't exist in the video anymore, so clause
// matching, ordinal filters ("the last part"), ranking, and duration
// enforcement all operate on what the user currently sees, not on footage
// already cut away.
func Resolve(client *llmclient.Client, plan model.EditPlan, table model.SegmentTable, excludedIDs map[string]bool) model.ResolveResult {
	var warnings []string
	var explanationParts []string

	activeSegments := make([]model.Segment, 0, len(table.Segments))
	for _, s := range table.Segments {
		if !excludedIDs[s.ID] {
			activeSegments = append(activeSegments, s)
		}
	}

	hasKeep := false
	for _, c := range plan.Clauses {
		if c.Op == model.OpKeep && c.Modality != model.ModalityRank {
			hasKeep = true
		}
	}

	keepIDs := map[string]bool{}
	removeIDs := map[string]bool{}
	if !hasKeep {
		for _, s := range activeSegments {
			keepIDs[s.ID] = true
		}
	}

	var rankScores map[string]float64
	var rankClause *model.Clause

	for _, clause := range plan.Clauses {
		result := resolveClause(client, clause, activeSegments)

		if clause.Modality == model.ModalityRank {
			rankScores = result.scores
			c := clause
			rankClause = &c
			continue
		}

		result.matchedIDs = applyOccurrenceFilter(clause, result.matchedIDs, activeSegments)

		count := len(result.matchedIDs)
		if count == 0 {
			warnings = append(warnings, fmt.Sprintf("no segments matched: %q (%s)", clause.Description, clause.Modality))
			continue
		}

		if clause.Op == model.OpKeep {
			for id := range result.matchedIDs {
				keepIDs[id] = true
			}
			explanationParts = append(explanationParts, fmt.Sprintf("kept %d segment(s) matching %q", count, clause.Description))
		} else {
			for id := range result.matchedIDs {
				removeIDs[id] = true
			}
			explanationParts = append(explanationParts, fmt.Sprintf("removed %d segment(s) matching %q", count, clause.Description))
		}
	}

	// REMOVE wins on overlap.
	finalKeep := map[string]bool{}
	for id := range keepIDs {
		if !removeIDs[id] {
			finalKeep[id] = true
		}
	}

	kept := make([]model.Segment, 0, len(finalKeep))
	for _, s := range activeSegments {
		if finalKeep[s.ID] {
			kept = append(kept, s)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Start < kept[j].Start })

	// effectiveDuration folds an explicit target_duration_seconds together
	// with an implicit per-style default (e.g. "make this suitable for
	// TikTok" alone implies a short punchy cut even with no number given).
	effectiveDuration := plan.GlobalConstraints.TargetDurationSeconds
	if effectiveDuration == nil {
		effectiveDuration = styleDefaultDuration(plan.GlobalConstraints.Style)
	}

	// A rank clause with no duration to enforce used to be a complete
	// no-op (see package docs on adaptiveRankSelect) - if nothing else is
	// going to narrow `kept` down, use the rank scores themselves to keep
	// only above-average material.
	if rankClause != nil && effectiveDuration == nil {
		before := len(kept)
		kept = adaptiveRankSelect(kept, rankScores)
		if len(kept) < before {
			explanationParts = append(explanationParts, fmt.Sprintf("kept the above-average segments for %q", rankClause.Description))
		}
	}

	if effectiveDuration != nil {
		var w string
		kept, w = enforceDuration(kept, *effectiveDuration, rankScores)
		if w != "" {
			warnings = append(warnings, w)
		}
		explanationParts = append(explanationParts, fmt.Sprintf("trimmed to target duration ~%.0fs", *effectiveDuration))
	}

	sort.Slice(kept, func(i, j int) bool { return kept[i].Start < kept[j].Start })

	keptSegmentIDs := make(map[string]bool, len(kept))
	for _, s := range kept {
		keptSegmentIDs[s.ID] = true
	}

	// clips carries each merged clip's average rank score plus its
	// chronological clamp bounds (computed from its true source-video
	// neighbors, before any reordering) so the story-reorder/pacing/beat
	// steps below can rearrange playback order without ever losing track
	// of what's actually adjacent to what in the source footage.
	clips := mergeIntoClipInfos(kept, rankScores, table.Duration)

	if plan.GlobalConstraints.ReorderForStory || plan.GlobalConstraints.Style == "trailer" {
		var reordered bool
		clips, reordered = reorderForStory(clips)
		if reordered {
			explanationParts = append(explanationParts, "reordered for a hook-first, payoff-last story arc")
		}
	}

	if plan.GlobalConstraints.Pacing == "fast" {
		var capped bool
		clips, capped = capFastPacing(clips)
		if capped {
			explanationParts = append(explanationParts, "shortened clips for faster pacing")
		}
	}

	if (plan.GlobalConstraints.CutOnBeat || plan.GlobalConstraints.Pacing == "fast") && len(table.Beats) > 0 {
		var snapped bool
		clips, snapped = snapToBeats(clips, table.Beats)
		if snapped {
			explanationParts = append(explanationParts, "snapped cuts to the nearest detected beat")
		}
	}

	edl := make([]model.Clip, len(clips))
	var totalSeconds float64
	for i, c := range clips {
		edl[i] = c.Clip
		totalSeconds += c.Clip.End - c.Clip.Start
	}

	if len(edl) == 0 {
		warnings = append(warnings, "resulting edit is empty - refusing to render; try a less restrictive request")
	}

	return model.ResolveResult{
		EDL:            edl,
		KeptSeconds:    totalSeconds,
		Warnings:       warnings,
		Explanation:    strings.Join(explanationParts, "; "),
		KeptSegmentIDs: keptSegmentIDs,
	}
}

func resolveClause(client *llmclient.Client, clause model.Clause, segments []model.Segment) clauseResult {
	switch clause.Modality {
	case model.ModalitySilence:
		return filterBy(clause, segments, func(s model.Segment) bool { return s.IsSilence })
	case model.ModalityFiller:
		return filterBy(clause, segments, func(s model.Segment) bool { return len(s.FillerWords) > 0 })
	case model.ModalitySpeaker:
		want := clause.StructuredFilter["speaker"]
		return filterBy(clause, segments, func(s model.Segment) bool { return want != "" && strings.EqualFold(s.Speaker, want) })
	case model.ModalitySceneType:
		want := clause.StructuredFilter["scene_type"]
		if want == "" {
			want = firstMatchingKeyword(clause.Description, []string{"outdoor", "indoor", "office"})
		}
		return filterBy(clause, segments, func(s model.Segment) bool { return want != "" && strings.EqualFold(s.SceneType, want) })
	case model.ModalityVisualTag:
		return filterBy(clause, segments, func(s model.Segment) bool { return tagsMatchDescription(s.VisualTags, clause.Description) })
	case model.ModalityRank:
		return clauseResult{clause: clause, matchedIDs: map[string]bool{}, scores: resolveRank(client, clause, segments)}
	case model.ModalityTranscriptSemantic, model.ModalityVisualSemantic:
		return resolveSemantic(client, clause, segments)
	default:
		return clauseResult{clause: clause, matchedIDs: map[string]bool{}}
	}
}

// applyOccurrenceFilter narrows a clause's matches down to a single ordinal
// occurrence - "the last attempt", "the first time", "the second shot" - when
// the intent parser flagged one via structured_filters.occurrence. This is a
// generic post-filter applied uniformly across every modality, so ordinal
// language doesn't need its own modality or per-feature handling.
func applyOccurrenceFilter(clause model.Clause, matchedIDs map[string]bool, segments []model.Segment) map[string]bool {
	occurrence := strings.ToLower(clause.StructuredFilter["occurrence"])
	if occurrence == "" || len(matchedIDs) <= 1 {
		return matchedIDs
	}

	var matched []model.Segment
	for _, s := range segments {
		if matchedIDs[s.ID] {
			matched = append(matched, s)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].Start < matched[j].Start })

	var pick model.Segment
	switch occurrence {
	case "first":
		pick = matched[0]
	case "last":
		pick = matched[len(matched)-1]
	case "nth":
		idx, err := strconv.Atoi(clause.StructuredFilter["occurrence_index"])
		if err != nil || idx < 1 || idx > len(matched) {
			return matchedIDs // can't resolve the index - fall back to the full match set
		}
		pick = matched[idx-1]
	default:
		return matchedIDs
	}
	return map[string]bool{pick.ID: true}
}

func filterBy(clause model.Clause, segments []model.Segment, pred func(model.Segment) bool) clauseResult {
	matched := map[string]bool{}
	for _, s := range segments {
		if pred(s) {
			matched[s.ID] = true
		}
	}
	return clauseResult{clause: clause, matchedIDs: matched}
}

func firstMatchingKeyword(description string, keywords []string) string {
	lower := strings.ToLower(description)
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return kw
		}
	}
	return ""
}

var wordRe = regexp.MustCompile(`[a-zA-Z]{4,}`)

func tagsMatchDescription(tags []string, description string) bool {
	words := wordRe.FindAllString(strings.ToLower(description), -1)
	for _, tag := range tags {
		tagLower := strings.ToLower(tag)
		for _, w := range words {
			if strings.Contains(tagLower, w) || strings.Contains(w, tagLower) {
				return true
			}
		}
	}
	return false
}

// --- Semantic resolution (LLM-judged, with a deterministic mock fallback) ---

type semanticSegmentView struct {
	ID         string   `json:"id"`
	Transcript string   `json:"transcript,omitempty"`
	Caption    string   `json:"visual_caption,omitempty"`
	Tags       []string `json:"visual_tags,omitempty"`
}

func toViews(segments []model.Segment) []semanticSegmentView {
	views := make([]semanticSegmentView, len(segments))
	for i, s := range segments {
		views[i] = semanticSegmentView{ID: s.ID, Transcript: s.Transcript, Caption: s.VisualCaption, Tags: s.VisualTags}
	}
	return views
}

func resolveSemantic(client *llmclient.Client, clause model.Clause, segments []model.Segment) clauseResult {
	if client.Enabled() {
		if matched, err := llmMatch(client, clause, segments); err == nil {
			return clauseResult{clause: clause, matchedIDs: matched}
		} else {
			log.Printf("router.resolveSemantic: NVIDIA API call failed for %q, falling back to mock: %v", clause.Description, err)
		}
	}
	return clauseResult{clause: clause, matchedIDs: mockSemanticMatch(clause, segments)}
}

// noTranscriptNote returns a prompt addendum warning the model that no
// segment has a real transcript, so semantic matching/ranking must be
// grounded entirely in visual_caption/visual_tags instead of assuming
// silence means "nothing happened here."
func noTranscriptNote(segments []model.Segment) string {
	for _, s := range segments {
		if strings.TrimSpace(s.Transcript) != "" {
			return ""
		}
	}
	return "\n\nNote: none of these segments have a speech transcript (no audio/speech detected, or " +
		"speech-to-text isn't available) - judge every segment using ONLY visual_caption/visual_tags."
}

func llmMatch(client *llmclient.Client, clause model.Clause, segments []model.Segment) (map[string]bool, error) {
	payload, _ := json.Marshal(toViews(segments))
	prompt := fmt.Sprintf(
		`Target: %q

Segments (JSON array, each has id + transcript and/or visual_caption/visual_tags; the array order IS the video's chronological order - the first element is earliest in the video, the last is latest):
%s

Return ONLY strict JSON: {"matched_ids": ["seg_001", ...]} listing every segment id that matches the target. If none match, return {"matched_ids": []}.

The target came from a spoken/typed user request and may contain typos, transcription errors, or informal/colloquial wording - interpret it charitably using context from the segments rather than requiring a literal/exact word match. For example, in context "nest" likely means "net", "hoop" and "basket" and "net" and "rim" can refer to the same object, and "throwing"/"tossing"/"shooting" can describe the same action. Only return no matches if the target genuinely describes something absent from every segment, not because the wording differs slightly.

Special cases:
- Relative-range targets ("everything before I enter the frame", "everything after the intro ends", "cut everything until the interview starts"): first find the segment(s) describing the boundary event, then use array order (see above) to include every segment positioned before/after it, as the target specifies.
- Retake/duplicate/mistake targets ("earlier retakes", "false starts", "repeated lines", "the take that got messed up"): compare each segment's transcript/visual_caption against every OTHER segment to find near-duplicate content (the same line, action, or beat happening more than once). Match every occurrence EXCEPT the best/cleanest one, which is usually the last (most recent) occurrence unless the target says otherwise.
- Off-topic targets ("off-topic conversation", "unrelated tangents", "stuff that doesn't belong"): first infer the dominant/majority topic from the bulk of the segments' transcripts, then match only the segments that clearly diverge from that dominant topic - don't match segments just because they differ slightly in wording from each other.%s`,
		clause.Description, string(payload), noTranscriptNote(segments),
	)
	reply, err := client.Chat([]llmclient.Message{
		{Role: "system", Content: "You are a precise but charitable video segment matcher for an editing tool. Requests may contain typos or loose wording - infer the intended meaning from context instead of demanding an exact literal match. When transcripts are empty, match using visual_caption/visual_tags only - never assume dialogue that isn't there. Segments are given in chronological video order; use that order to resolve before/after/range language, and compare segments against each other to spot retakes or duplicate content when asked."},
		{Role: "user", Content: prompt},
	}, 1000)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		MatchedIDs []string `json:"matched_ids"`
	}
	if err := json.Unmarshal([]byte(extractJSON(reply)), &parsed); err != nil {
		return nil, err
	}
	matched := map[string]bool{}
	for _, id := range parsed.MatchedIDs {
		matched[id] = true
	}
	return matched, nil
}

var jsonBlockRe = regexp.MustCompile(`(?s)\{.*\}`)

func extractJSON(text string) string {
	if m := jsonBlockRe.FindString(text); m != "" {
		return m
	}
	return text
}

// mockSemanticMatch: simple substring match against transcript/caption/tags.
// Deliberately dumb - it exists so the router is testable end-to-end before
// a text-model key is configured, not as a replacement for real semantic
// matching.
func mockSemanticMatch(clause model.Clause, segments []model.Segment) map[string]bool {
	words := wordRe.FindAllString(strings.ToLower(clause.Description), -1)
	matched := map[string]bool{}
	for _, s := range segments {
		haystack := strings.ToLower(s.Transcript + " " + s.VisualCaption + " " + strings.Join(s.VisualTags, " "))
		for _, w := range words {
			if len(w) >= 4 && strings.Contains(haystack, w) {
				matched[s.ID] = true
				break
			}
		}
	}
	return matched
}

func resolveRank(client *llmclient.Client, clause model.Clause, segments []model.Segment) map[string]float64 {
	if client.Enabled() {
		if scores, err := llmRank(client, clause, segments); err == nil {
			return scores
		} else {
			log.Printf("router.resolveRank: NVIDIA API call failed for %q, falling back to mock: %v", clause.Description, err)
		}
	}
	scores := make(map[string]float64, len(segments))
	for _, s := range segments {
		score := s.EnergyScore
		if len(s.FillerWords) > 0 {
			score -= 0.1
		}
		if s.IsSilence {
			score -= 0.3
		}
		scores[s.ID] = score
	}
	return scores
}

func llmRank(client *llmclient.Client, clause model.Clause, segments []model.Segment) (map[string]float64, error) {
	payload, _ := json.Marshal(toViews(segments))
	prompt := fmt.Sprintf(
		`Ranking criterion: %q

Segments (JSON array, each has id + transcript and/or visual_caption/visual_tags):
%s

Score every segment from 0.0 (worst match) to 1.0 (best match) against the criterion. Return ONLY strict JSON: {"scores": {"seg_001": 0.8, ...}} with an entry for every segment id.

The criterion came from a spoken/typed user request and may contain typos or informal wording - interpret it charitably using context from the segments rather than requiring a literal/exact word match.%s`,
		clause.Description, string(payload), noTranscriptNote(segments),
	)
	reply, err := client.Chat([]llmclient.Message{
		{Role: "system", Content: "You are a precise but charitable video segment ranking judge for an editing tool. Requests may contain typos or loose wording - infer the intended meaning from context. When transcripts are empty, judge using visual_caption/visual_tags only - never assume dialogue that isn't there."},
		{Role: "user", Content: prompt},
	}, 1200)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Scores map[string]float64 `json:"scores"`
	}
	if err := json.Unmarshal([]byte(extractJSON(reply)), &parsed); err != nil {
		return nil, err
	}
	return parsed.Scores, nil
}

// --- Selection ---

// adaptiveRankSelect is the fallback selection mechanism for a rank clause
// that has no duration to enforce ("keep only the important parts", "keep
// the funniest moments" with no length given) - without this, such a
// request was previously a total no-op (kept defaulted to everything, and
// nothing ever narrowed it down). It keeps only above-average material
// rather than guessing an arbitrary fixed duration/percentage. Since the
// highest score is always >= the mean, this can only empty out `kept` if it
// was already empty going in - it deliberately does NOT fall back to "keep
// everything" on empty, since that would resurrect content some other
// REMOVE clause already cut.
func adaptiveRankSelect(kept []model.Segment, scores map[string]float64) []model.Segment {
	if len(kept) == 0 || scores == nil {
		return kept
	}
	var sum float64
	for _, s := range kept {
		sum += scores[s.ID]
	}
	mean := sum / float64(len(kept))
	selected := make([]model.Segment, 0, len(kept))
	for _, s := range kept {
		if scores[s.ID] >= mean {
			selected = append(selected, s)
		}
	}
	return selected
}

// enforceDuration greedily selects highest-scored segments (or, absent
// scores, the original/chronological order) until the target duration is
// reached, then restores chronological order for the final cut.
func enforceDuration(kept []model.Segment, targetSeconds float64, scores map[string]float64) ([]model.Segment, string) {
	ordered := make([]model.Segment, len(kept))
	copy(ordered, kept)
	if scores != nil {
		sort.SliceStable(ordered, func(i, j int) bool { return scores[ordered[i].ID] > scores[ordered[j].ID] })
	}

	var selected []model.Segment
	var total float64
	for _, s := range ordered {
		if total >= targetSeconds {
			break
		}
		selected = append(selected, s)
		total += s.End - s.Start
	}

	sort.Slice(selected, func(i, j int) bool { return selected[i].Start < selected[j].Start })

	warning := ""
	if total < targetSeconds*0.6 {
		warning = fmt.Sprintf("available matching content (%.0fs) falls well short of the requested %.0fs target", total, targetSeconds)
	}
	return selected, warning
}

// clipInfo is an internal, router-only view of a merged clip: alongside the
// public model.Clip{Start,End}, it carries the clip's average rank score
// (for story reordering/selection) and its chronological clamp bounds - the
// midpoint gap to its true source-video neighbors, computed before any
// reordering - so later steps (story reorder, beat-snap) can never let a
// clip's edge drift into a neighboring clip's footage, even after the
// clips have been reordered for playback.
type clipInfo struct {
	Clip     model.Clip
	avgScore float64
	minClamp float64
	maxClamp float64
}

// mergeIntoClipInfos coalesces adjacent kept segments (no gap between them)
// into a single clip - same adjacency rule the router has always used, so
// the render step doesn't produce a needless cut where the footage was
// already continuous - and additionally computes each clip's avgScore and
// clamp bounds as described on clipInfo.
func mergeIntoClipInfos(kept []model.Segment, scores map[string]float64, totalDuration float64) []clipInfo {
	type acc struct {
		clip     model.Clip
		scoreSum float64
		count    int
	}
	var accs []acc
	const adjacencyEpsilon = 0.05

	for _, s := range kept {
		score := scores[s.ID]
		if len(accs) > 0 && s.Start-accs[len(accs)-1].clip.End <= adjacencyEpsilon {
			last := &accs[len(accs)-1]
			last.clip.End = s.End
			last.scoreSum += score
			last.count++
			continue
		}
		accs = append(accs, acc{clip: model.Clip{Start: s.Start, End: s.End}, scoreSum: score, count: 1})
	}

	clips := make([]clipInfo, len(accs))
	for i, a := range accs {
		avg := 0.0
		if a.count > 0 {
			avg = a.scoreSum / float64(a.count)
		}
		minClamp := 0.0
		if i > 0 {
			minClamp = (accs[i-1].clip.End + a.clip.Start) / 2
		}
		maxClamp := totalDuration
		if i < len(accs)-1 {
			maxClamp = (a.clip.End + accs[i+1].clip.Start) / 2
		}
		clips[i] = clipInfo{Clip: a.clip, avgScore: avg, minClamp: minClamp, maxClamp: maxClamp}
	}
	return clips
}

// reorderForStory implements "start with the strongest hook, end with the
// biggest payoff": the highest-avg-score clip moves to the front, the
// second-highest moves to the end, and everything else keeps its original
// chronological order in between. It's a no-op (returns false) when there
// are too few clips to meaningfully reorder or when no clip carries a
// nonzero score (nothing to judge "strongest" by).
func reorderForStory(clips []clipInfo) ([]clipInfo, bool) {
	if len(clips) <= 2 {
		return clips, false
	}
	hasScore := false
	for _, c := range clips {
		if c.avgScore != 0 {
			hasScore = true
			break
		}
	}
	if !hasScore {
		return clips, false
	}

	type ranked struct {
		idx   int
		score float64
	}
	order := make([]ranked, len(clips))
	for i, c := range clips {
		order[i] = ranked{i, c.avgScore}
	}
	// Score desc, then original chronological index asc - a deterministic
	// tie-break so equally-scored clips (e.g. a flat mock-fallback score)
	// don't produce a different hook/payoff pick between runs.
	sort.SliceStable(order, func(i, j int) bool {
		if order[i].score != order[j].score {
			return order[i].score > order[j].score
		}
		return order[i].idx < order[j].idx
	})
	hookIdx, payoffIdx := order[0].idx, order[1].idx

	result := make([]clipInfo, 0, len(clips))
	result = append(result, clips[hookIdx])
	for i, c := range clips {
		if i == hookIdx || i == payoffIdx {
			continue
		}
		result = append(result, c)
	}
	result = append(result, clips[payoffIdx])
	return result, true
}

// capFastPacing shortens any clip longer than fastPacingMaxClipSeconds by
// trimming its tail - a real, visible fast-pacing effect (shorter average
// shot length) rather than adding invisible internal cut points to
// contiguous footage.
func capFastPacing(clips []clipInfo) ([]clipInfo, bool) {
	applied := false
	out := make([]clipInfo, len(clips))
	for i, c := range clips {
		if c.Clip.End-c.Clip.Start > fastPacingMaxClipSeconds {
			c.Clip.End = c.Clip.Start + fastPacingMaxClipSeconds
			applied = true
		}
		out[i] = c
	}
	return out, applied
}

func nearestBeat(t float64, beats []float64) (float64, bool) {
	best := 0.0
	bestDiff := beatSnapToleranceSeconds
	found := false
	for _, b := range beats {
		d := math.Abs(b - t)
		if d <= bestDiff {
			best, bestDiff, found = b, d, true
		}
	}
	return best, found
}

// snapToBeats nudges each clip's outer start/end edges onto the nearest
// detected beat within tolerance - the honest interpretation of "cut on the
// beat" for a trim/concat-only engine: existing cut points land rhythmically
// rather than inventing new cuts inside otherwise-contiguous footage. Each
// clip's minClamp/maxClamp (computed pre-reorder, from its true
// source-video neighbors) keeps a snap from ever crossing into a
// neighboring clip's footage, even though clips may now be in a different
// playback order.
func snapToBeats(clips []clipInfo, beats []float64) ([]clipInfo, bool) {
	if len(beats) == 0 {
		return clips, false
	}
	applied := false
	out := make([]clipInfo, len(clips))
	for i, c := range clips {
		if b, ok := nearestBeat(c.Clip.Start, beats); ok && b > c.minClamp && b < c.Clip.End {
			c.Clip.Start = b
			applied = true
		}
		if b, ok := nearestBeat(c.Clip.End, beats); ok && b < c.maxClamp && b > c.Clip.Start {
			c.Clip.End = b
			applied = true
		}
		out[i] = c
	}
	return out, applied
}

