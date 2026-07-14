package router

import (
	"testing"

	"trimengine/internal/llmclient"
	"trimengine/internal/model"
)

func mockClient() *llmclient.Client {
	return llmclient.New("http://unused", "", "unused")
}

func sampleTable() model.SegmentTable {
	return model.SegmentTable{
		Duration: 40,
		Segments: []model.Segment{
			{ID: "seg_000", Start: 0, End: 5, Transcript: "so um today we're going to talk", FillerWords: []string{"um"}, VisualCaption: "person facing camera indoors", VisualTags: []string{"indoor", "person"}, EnergyScore: 0.4},
			{ID: "seg_001", Start: 5, End: 8, IsSilence: true, VisualCaption: "static shot", VisualTags: []string{"indoor"}, EnergyScore: 0.05},
			{ID: "seg_002", Start: 8, End: 20, Transcript: "let's start the interview with our guest", VisualCaption: "two people talking on a couch", VisualTags: []string{"indoor", "interview"}, EnergyScore: 0.7},
			{ID: "seg_003", Start: 20, End: 30, Transcript: "here is some b-roll of coffee being made", VisualCaption: "man pouring coffee at a counter", VisualTags: []string{"indoor", "coffee", "b-roll"}, EnergyScore: 0.3},
			{ID: "seg_004", Start: 30, End: 40, Transcript: "thanks for watching see you next time", VisualCaption: "person waving goodbye indoors", VisualTags: []string{"indoor", "outro"}, EnergyScore: 0.5},
		},
	}
}

func hasClip(edl []model.Clip, start, end float64) bool {
	for _, c := range edl {
		if c.Start == start && c.End == end {
			return true
		}
	}
	return false
}

func TestResolve_RemoveSilence(t *testing.T) {
	plan := model.EditPlan{Clauses: []model.Clause{
		{Op: model.OpRemove, Modality: model.ModalitySilence, Description: "silence and pauses"},
	}}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})

	for _, c := range result.EDL {
		if c.Start == 5 && c.End == 8 {
			t.Fatalf("silence segment should have been removed, got EDL %+v", result.EDL)
		}
	}
	// seg_000 (0-5) and seg_002..seg_004 (8-40) should remain, merged around the gap.
	if !hasClip(result.EDL, 0, 5) {
		t.Fatalf("expected clip [0,5] to remain, got %+v", result.EDL)
	}
}

func TestResolve_RemoveFillerWords(t *testing.T) {
	plan := model.EditPlan{Clauses: []model.Clause{
		{Op: model.OpRemove, Modality: model.ModalityFiller, Description: "filler words"},
	}}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})
	if hasClip(result.EDL, 0, 5) {
		t.Fatalf("segment with filler words should have been removed, got %+v", result.EDL)
	}
}

func TestResolve_KeepOnlyInterview(t *testing.T) {
	plan := model.EditPlan{Clauses: []model.Clause{
		{Op: model.OpKeep, Modality: model.ModalityTranscriptSemantic, Description: "the interview segment"},
	}}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})
	if len(result.EDL) != 1 || !hasClip(result.EDL, 8, 20) {
		t.Fatalf("expected only the interview clip [8,20] to remain, got %+v", result.EDL)
	}
}

func TestResolve_RemoveCoffeeMakingShots(t *testing.T) {
	// Tests generalization: no hardcoded "coffee" handler exists - this
	// resolves purely through mock semantic substring matching against the
	// clause description vs. transcript/caption/tags.
	plan := model.EditPlan{Clauses: []model.Clause{
		{Op: model.OpRemove, Modality: model.ModalityVisualSemantic, Description: "the coffee-making shots"},
	}}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})
	if hasClip(result.EDL, 20, 30) {
		t.Fatalf("coffee segment [20,30] should have been removed, got %+v", result.EDL)
	}
}

func TestResolve_DurationConstraintTrimsToTarget(t *testing.T) {
	target := 10.0
	plan := model.EditPlan{
		Clauses:           []model.Clause{{Op: model.OpKeep, Modality: model.ModalityRank, Description: "most important parts"}},
		GlobalConstraints: model.GlobalConstraints{TargetDurationSeconds: &target, Ranking: "best"},
	}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})
	// Greedy selection can overshoot by up to one segment's length (it adds
	// a segment, then re-checks); the longest segment here is 12s.
	if result.KeptSeconds < target || result.KeptSeconds > target+12 {
		t.Fatalf("expected kept duration near target %v (allowing one segment of overshoot), got %v", target, result.KeptSeconds)
	}
}

func TestResolve_NoMatchProducesWarningNotCrash(t *testing.T) {
	plan := model.EditPlan{Clauses: []model.Clause{
		{Op: model.OpRemove, Modality: model.ModalityTranscriptSemantic, Description: "zzz_nonexistent_topic_zzz"},
	}}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})
	if len(result.Warnings) == 0 {
		t.Fatalf("expected a warning for a clause matching nothing")
	}
	if len(result.EDL) == 0 {
		t.Fatalf("unrelated content should still be kept when a clause matches nothing")
	}
}

func TestResolve_EmptyResultRefusesRatherThanEmptyVideo(t *testing.T) {
	plan := model.EditPlan{Clauses: []model.Clause{
		{Op: model.OpKeep, Modality: model.ModalityTranscriptSemantic, Description: "zzz_nonexistent_topic_zzz"},
	}}
	result := Resolve(mockClient(), plan, sampleTable(), map[string]bool{})
	if len(result.EDL) != 0 {
		t.Fatalf("expected empty EDL when nothing matches a KEEP-only plan, got %+v", result.EDL)
	}
	found := false
	for _, w := range result.Warnings {
		if w == "resulting edit is empty - refusing to render; try a less restrictive request" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected explicit empty-result warning, got %+v", result.Warnings)
	}
}
