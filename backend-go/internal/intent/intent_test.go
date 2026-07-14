package intent

import (
	"testing"

	"trimengine/internal/llmclient"
	"trimengine/internal/model"
)

// unconfigured client - no API key, exercises the mock fallback path.
func mockClient() *llmclient.Client {
	return llmclient.New("http://unused", "", "unused")
}

func TestParse_SilenceRemoval(t *testing.T) {
	plan, isMock, err := Parse(mockClient(), "Remove pauses and silences.")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isMock {
		t.Fatalf("expected mock parse without an API key")
	}
	if len(plan.Clauses) != 1 || plan.Clauses[0].Modality != model.ModalitySilence || plan.Clauses[0].Op != model.OpRemove {
		t.Fatalf("expected a single REMOVE/silence clause, got %+v", plan.Clauses)
	}
}

func TestParse_FillerWords(t *testing.T) {
	plan, _, _ := Parse(mockClient(), "Remove filler words (um, uh, hmm).")
	if len(plan.Clauses) != 1 || plan.Clauses[0].Modality != model.ModalityFiller {
		t.Fatalf("expected a filler clause, got %+v", plan.Clauses)
	}
}

func TestParse_DurationTarget(t *testing.T) {
	plan, _, _ := Parse(mockClient(), "Make this under 30 seconds.")
	if plan.GlobalConstraints.TargetDurationSeconds == nil || *plan.GlobalConstraints.TargetDurationSeconds != 30 {
		t.Fatalf("expected target_duration_seconds=30, got %+v", plan.GlobalConstraints)
	}
}

func TestParse_KeepOnlyInterview(t *testing.T) {
	plan, _, _ := Parse(mockClient(), "Keep only the interview.")
	if len(plan.Clauses) != 1 || plan.Clauses[0].Op != model.OpKeep {
		t.Fatalf("expected a single KEEP clause, got %+v", plan.Clauses)
	}
}

func TestParse_VagueRequestAsksForClarification(t *testing.T) {
	plan, _, _ := Parse(mockClient(), "fix")
	if !plan.ClarificationNeeded {
		t.Fatalf("expected clarification_needed for an underspecified 1-word prompt")
	}
}
