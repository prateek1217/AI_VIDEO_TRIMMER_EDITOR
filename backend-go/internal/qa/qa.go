// Package qa answers factual questions about a video using the same
// per-video segment table the router resolves edit clauses against. It is
// the QUESTION side of the classify.Classify split - it never changes the
// video, it only reads the segment table and returns a text answer.
package qa

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"trimengine/internal/llmclient"
	"trimengine/internal/model"
)

type segmentView struct {
	ID         string   `json:"id"`
	Start      float64  `json:"start"`
	End        float64  `json:"end"`
	Speaker    string   `json:"speaker,omitempty"`
	Transcript string   `json:"transcript,omitempty"`
	Caption    string   `json:"visual_caption,omitempty"`
	Tags       []string `json:"visual_tags,omitempty"`
}

func toViews(segments []model.Segment) []segmentView {
	views := make([]segmentView, len(segments))
	for i, s := range segments {
		views[i] = segmentView{ID: s.ID, Start: s.Start, End: s.End, Speaker: s.Speaker, Transcript: s.Transcript, Caption: s.VisualCaption, Tags: s.VisualTags}
	}
	return views
}

// Answer produces a natural-language answer to a question about the video.
// It never touches the router or renders anything - it's a read-only view
// over the already-built segment table.
func Answer(client *llmclient.Client, question string, table model.SegmentTable) (string, bool, error) {
	if !client.Enabled() {
		return mockAnswer(table), true, nil
	}

	payload, err := json.Marshal(toViews(table.Segments))
	if err != nil {
		log.Printf("qa.Answer: marshaling segment table failed, falling back to mock: %v", err)
		return mockAnswer(table), true, nil
	}

	transcriptNote := ""
	if table.Meta.ASRMock {
		transcriptNote = "\n\nNote: this video has no speech transcript available (no audio/speech detected, or " +
			"speech-to-text isn't wired up yet) - every segment's \"transcript\" field is empty. Answer using ONLY " +
			"visual_caption/visual_tags. Do not invent or assume any spoken dialogue, narration, or audio content."
	}

	prompt := fmt.Sprintf(
		`Question: %q

Video duration: %.1fs. Segments (JSON array, chronological, each with id/start/end/speaker/transcript/visual_caption/visual_tags):
%s

Answer the question concisely using ONLY this data. If it doesn't contain enough information to answer confidently, say so plainly instead of guessing.%s`,
		question, table.Duration, string(payload), transcriptNote,
	)

	reply, err := client.Chat([]llmclient.Message{
		{Role: "system", Content: "You are a precise assistant answering questions about a video using only its per-segment transcript and visual metadata. If transcript fields are empty, rely entirely on visual_caption/visual_tags and never fabricate spoken content."},
		{Role: "user", Content: prompt},
	}, 400)
	if err != nil {
		log.Printf("qa.Answer: NVIDIA API call failed, falling back to mock: %v", err)
		return mockAnswer(table), true, nil
	}
	return strings.TrimSpace(reply), false, nil
}

func mockAnswer(table model.SegmentTable) string {
	return fmt.Sprintf(
		"I can't answer questions about the footage yet without NVIDIA_TEXT_API_KEY configured (mock mode). "+
			"The video is %.0fs across %d analyzed segment(s) - add the key to get a real answer grounded in the transcript and visuals.",
		table.Duration, len(table.Segments),
	)
}
