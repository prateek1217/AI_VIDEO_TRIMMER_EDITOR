// Command samplegen runs a fixed list of natural-language trim prompts
// (drawn from task.txt) through the real intent-parse -> router-resolve
// pipeline against a hand-built segment table, and prints a report of the
// resulting edit plan, EDL, and explanation for each. It exists to produce
// the assignment's "sample outputs for at least 20 different prompts"
// deliverable without requiring a real video, ffmpeg, or NVIDIA API keys
// (it runs the same mock fallbacks the live server uses when keys aren't
// configured yet).
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"trimengine/internal/intent"
	"trimengine/internal/llmclient"
	"trimengine/internal/model"
	"trimengine/internal/router"
)

func sampleTable() model.SegmentTable {
	segs := []model.Segment{
		{ID: "seg_00", Start: 0, End: 4, Speaker: "host", SceneType: "intro", Transcript: "hey everyone welcome back to the channel", VisualCaption: "person waving at camera in front of a title card", VisualTags: []string{"intro", "indoor"}, EnergyScore: 0.6},
		{ID: "seg_01", Start: 4, End: 7, IsSilence: true, VisualCaption: "static shot, nobody speaking", VisualTags: []string{"indoor"}, EnergyScore: 0.05},
		{ID: "seg_02", Start: 7, End: 11, Speaker: "host", SceneType: "office", Transcript: "um so uh today we're gonna uh talk about the new product", FillerWords: []string{"um", "uh", "uh"}, VisualCaption: "person at a desk with a laptop", VisualTags: []string{"indoor", "office", "laptop"}, EnergyScore: 0.4},
		{ID: "seg_03", Start: 11, End: 13, Speaker: "host", Transcript: "wait sorry let me start that again", VisualCaption: "person laughing at a mistake and restarting", VisualTags: []string{"retake", "indoor"}, EnergyScore: 0.5},
		{ID: "seg_04", Start: 13, End: 25, Speaker: "guest", SceneType: "interview", Transcript: "let's welcome our guest to talk about the product roadmap", VisualCaption: "two people talking on a couch, interview setup", VisualTags: []string{"interview", "indoor"}, EnergyScore: 0.7},
		{ID: "seg_05", Start: 25, End: 29, Speaker: "person_a", Transcript: "", VisualCaption: "person A walking across the room carrying a laptop", VisualTags: []string{"walking", "laptop", "person_a"}, EnergyScore: 0.3},
		{ID: "seg_06", Start: 29, End: 37, SceneType: "kitchen", Transcript: "here is some b-roll of coffee being made in the kitchen", VisualCaption: "man pouring coffee at a kitchen counter", VisualTags: []string{"b-roll", "coffee", "kitchen"}, EnergyScore: 0.3},
		{ID: "seg_07", Start: 37, End: 41, Speaker: "host", SceneType: "office", Transcript: "so pricing starts at forty nine dollars a month for the pro plan", VisualCaption: "person at a desk with a laptop", VisualTags: []string{"indoor", "office"}, EnergyScore: 0.4},
		{ID: "seg_08", Start: 41, End: 45, Speaker: "host", Transcript: "everyone bursts out laughing at the joke", VisualCaption: "group laughing together", VisualTags: []string{"laughing", "funny"}, EnergyScore: 0.9},
		{ID: "seg_09", Start: 45, End: 49, Transcript: "the audience claps enthusiastically", VisualCaption: "audience clapping", VisualTags: []string{"clapping", "audience"}, EnergyScore: 0.8},
		{ID: "seg_10", Start: 49, End: 54, SceneType: "outdoor", Transcript: "walking outside in the sunny park", VisualCaption: "person walking outside in a sunny park", VisualTags: []string{"outdoor", "walking"}, EnergyScore: 0.5},
		{ID: "seg_11", Start: 54, End: 61, Speaker: "host", SceneType: "office", Transcript: "let me draw this on the whiteboard to explain the architecture", VisualCaption: "person drawing a diagram on a whiteboard", VisualTags: []string{"whiteboard", "office"}, EnergyScore: 0.5},
		{ID: "seg_12", Start: 61, End: 65, Speaker: "person_a", Transcript: "checking phone notifications during the call", VisualCaption: "person A looking at phone in hand", VisualTags: []string{"phone", "person_a"}, EnergyScore: 0.2},
		{ID: "seg_13", Start: 65, End: 69, Speaker: "guest", Transcript: "what made you start this company?", VisualCaption: "guest asking a question, interview setup", VisualTags: []string{"interview", "question"}, EnergyScore: 0.6},
		{ID: "seg_14", Start: 69, End: 75, Speaker: "host", Transcript: "well it started as a side project back in college", VisualCaption: "host answering, interview setup", VisualTags: []string{"interview", "answer"}, EnergyScore: 0.6},
		{ID: "seg_15", Start: 75, End: 79, Transcript: "this video is sponsored by our friends at acme", VisualCaption: "sponsor card overlay", VisualTags: []string{"sponsor"}, EnergyScore: 0.3},
		{ID: "seg_16", Start: 79, End: 83, Transcript: "anyway totally unrelated but did you watch the game last night", VisualCaption: "host chatting casually", VisualTags: []string{"off-topic"}, EnergyScore: 0.3},
		{ID: "seg_17", Start: 83, End: 89, Speaker: "host", Transcript: "so today we're gonna talk about the new product", VisualCaption: "person at a desk with a laptop, repeated setup", VisualTags: []string{"repeat", "office", "laptop"}, EnergyScore: 0.4},
		{ID: "seg_18", Start: 89, End: 95, Speaker: "host", Transcript: "gets emotional talking about the team's journey, voice cracking", VisualCaption: "host tearing up while speaking", VisualTags: []string{"emotional"}, EnergyScore: 0.8},
		{ID: "seg_19", Start: 95, End: 99, VisualCaption: "close-up shot of a surprised reaction", VisualTags: []string{"close-up", "reaction"}, EnergyScore: 0.7},
		{ID: "seg_20", Start: 99, End: 105, VisualCaption: "close-up of the product on the table, no one speaking", VisualTags: []string{"product", "close-up"}, EnergyScore: 0.4},
		{ID: "seg_21", Start: 105, End: 109, IsSilence: true, VisualCaption: "dead time between clips", VisualTags: []string{"indoor"}, EnergyScore: 0.05},
		{ID: "seg_22", Start: 109, End: 116, Speaker: "host", SceneType: "outro", Transcript: "thanks for watching don't forget to subscribe, see you next time", VisualCaption: "person waving goodbye indoors", VisualTags: []string{"outro", "indoor"}, EnergyScore: 0.5},
	}
	return model.SegmentTable{Duration: 116, Segments: segs}
}

var prompts = []string{
	// Basic edits
	"Remove pauses and silences.",
	"Remove filler words.",
	"Remove retakes and mistakes.",
	"Remove dead time between clips.",
	"Keep only the final take.",
	// Scene-based trimming
	"Remove the part where I'm laughing.",
	"Remove the intro.",
	"Remove the outro.",
	"Remove all B-roll.",
	"Keep only the interview.",
	"Remove the coffee-making shots.",
	"Keep only outdoor scenes.",
	"Remove all scenes inside the office.",
	"Remove all scenes with my laptop visible.",
	// Person & object-based edits
	"Remove every shot where Person A appears.",
	"Keep only the shots where I'm speaking.",
	"Remove scenes with my phone in hand.",
	"Keep only shots with the product visible.",
	"Remove all shots with the whiteboard.",
	// Emotion & action-based edits
	"Keep the funniest moments.",
	"Remove all laughing.",
	"Keep only emotional moments.",
	"Keep moments where people are clapping.",
	"Remove all walking shots.",
	"Keep only close-up reactions.",
	// Speech & content-based edits
	"Remove every time I mention pricing.",
	"Keep only product-related discussion.",
	"Remove sponsor mentions.",
	"Remove repeated sentences.",
	"Keep only questions.",
	"Remove off-topic conversations.",
	// Intelligent understanding / duration & style
	"Make it shorter.",
	"Make this under 30 seconds.",
	"Create a 60-second version.",
	"Make it more engaging.",
	"Remove boring moments.",
	"Focus on the product.",
	"Make this suitable for social media.",
	// Deliberately unseen / edge-case prompts (no dedicated handler anywhere)
	"Cut anything where someone is checking their phone instead of paying attention.",
	"Ok",
}

func main() {
	client := llmclient.New("http://unused", "", "unused") // no API key -> mock mode throughout
	table := sampleTable()

	fmt.Printf("# Sample Outputs - Personalized AI Trim Engine\n\n")
	fmt.Printf("Generated against a fixed %.0fs mock segment table (%d segments) covering every task.txt category, ", table.Duration, len(table.Segments))
	fmt.Printf("running the exact intent-parse -> router-resolve code paths used by the live server. ")
	fmt.Printf("No NVIDIA_TEXT_API_KEY is configured in this run, so every prompt goes through the deterministic mock fallback ")
	fmt.Printf("(`intent.mockParse` + `router.mockSemanticMatch`) - the same fallback the live server uses until real keys are added.\n\n")
	fmt.Printf("---\n\n")

	for i, prompt := range prompts {
		plan, isMock, err := intent.Parse(client, prompt)
		fmt.Printf("## %d. \"%s\"\n\n", i+1, prompt)
		if err != nil {
			fmt.Printf("Error parsing intent: %v\n\n---\n\n", err)
			continue
		}

		planJSON, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Printf("**Edit plan** (mock=%v):\n```json\n%s\n```\n\n", isMock, string(planJSON))

		if plan.ClarificationNeeded {
			fmt.Printf("**Result:** clarification requested - %q\n\n---\n\n", plan.ClarificationQuestion)
			continue
		}

		result := router.Resolve(client, plan, table, map[string]bool{})
		fmt.Printf("**Explanation:** %s\n\n", orNone(result.Explanation))
		fmt.Printf("**EDL:** %s\n\n", formatEDL(result.EDL))
		fmt.Printf("**Kept:** %.1fs / %.0fs\n\n", result.KeptSeconds, table.Duration)
		if len(result.Warnings) > 0 {
			fmt.Printf("**Warnings:** %s\n\n", strings.Join(result.Warnings, "; "))
		}
		fmt.Printf("---\n\n")
	}
}

func orNone(s string) string {
	if s == "" {
		return "(no clause explanations - constraint-only plan)"
	}
	return s
}

func formatEDL(edl []model.Clip) string {
	if len(edl) == 0 {
		return "*(empty - refused rather than render nothing)*"
	}
	parts := make([]string, len(edl))
	for i, c := range edl {
		parts[i] = fmt.Sprintf("[%.1f-%.1f]", c.Start, c.End)
	}
	return strings.Join(parts, " ")
}
