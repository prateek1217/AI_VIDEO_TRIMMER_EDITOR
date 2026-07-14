// Package model holds the data contracts shared across the Go server:
// the segment table (produced by the Python worker) and the edit plan
// (produced by the intent parser, consumed by the router).
package model

// Segment mirrors the Python worker's per-segment record.
type Segment struct {
	ID            string   `json:"id"`
	Start         float64  `json:"start"`
	End           float64  `json:"end"`
	Transcript    string   `json:"transcript"`
	Speaker       string   `json:"speaker"`
	IsSilence     bool     `json:"is_silence"`
	FillerWords   []string `json:"filler_words"`
	VisualCaption string   `json:"visual_caption"`
	VisualTags    []string `json:"visual_tags"`
	AudioEvents   []string `json:"audio_events"`
	SceneType     string   `json:"scene_type"`
	EnergyScore   float64  `json:"energy_score"`
}

type SegmentTableMeta struct {
	ASRMock    bool `json:"asr_mock"`
	VisionMock bool `json:"vision_mock"`
}

// SegmentTable is the full per-video perception artifact, built once at
// ingestion time and reused across every prompt for that video.
type SegmentTable struct {
	Duration float64          `json:"duration"`
	Beats    []float64        `json:"beats"`
	Segments []Segment        `json:"segments"`
	Meta     SegmentTableMeta `json:"meta"`
}

// Modality is the fixed, small set of resolution strategies the router
// knows about. New prompt phrasings must map onto one of these, not onto a
// new modality - that's what keeps the system from becoming a per-feature
// handler list.
type Modality string

const (
	ModalitySilence            Modality = "silence"
	ModalityFiller             Modality = "filler"
	ModalitySpeaker            Modality = "speaker"
	ModalitySceneType          Modality = "scene_type"
	ModalityVisualTag          Modality = "visual_tag"
	ModalityTranscriptSemantic Modality = "transcript_semantic"
	ModalityVisualSemantic     Modality = "visual_semantic"
	ModalityRank               Modality = "rank"
)

type Op string

const (
	OpKeep   Op = "KEEP"
	OpRemove Op = "REMOVE"
)

type Clause struct {
	Op               Op                `json:"op"`
	Modality         Modality          `json:"modality"`
	Description      string            `json:"description"`
	StructuredFilter map[string]string `json:"structured_filters"`
	Confidence       float64           `json:"confidence"`
}

type GlobalConstraints struct {
	TargetDurationSeconds *float64 `json:"target_duration_seconds"`
	Style                 string   `json:"style"`
	Pacing                string   `json:"pacing"`
	Ranking               string   `json:"ranking"`
	ReorderForStory       bool     `json:"reorder_for_story"`
	CutOnBeat             bool     `json:"cut_on_beat"`
}

type EditPlan struct {
	Clauses               []Clause          `json:"clauses"`
	GlobalConstraints     GlobalConstraints `json:"global_constraints"`
	ClarificationNeeded   bool              `json:"clarification_needed"`
	ClarificationQuestion string            `json:"clarification_question"`
}

type Clip struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// ResolveResult is what the router hands back to the API layer: the final
// cut list plus enough bookkeeping to explain the edit and surface warnings.
type ResolveResult struct {
	EDL            []Clip
	KeptSeconds    float64
	Warnings       []string
	Explanation    string
	KeptSegmentIDs map[string]bool // segment IDs that survived this turn - used to update session-level cumulative exclusion
}
