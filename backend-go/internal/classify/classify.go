// Package classify is the routing step for chat messages: it decides
// whether a message is a QUESTION (answered from the segment table, no
// video output) or a TASK (compiled into an EditPlan and rendered). This is
// intentionally a single, fixed two-way classification - not a per-feature
// router - so it generalizes the same way the intent/router packages do.
package classify

import (
	"log"
	"strings"

	"trimengine/internal/llmclient"
)

type Kind string

const (
	KindQuestion Kind = "question"
	KindTask     Kind = "task"
)

const systemPrompt = `Classify the user's message about their video into exactly one category.
Respond with ONLY a single word, no punctuation, no explanation: QUESTION or TASK.

QUESTION = the user wants to be told something about the video (counts, descriptions, yes/no, explanations) - nothing about the video itself should change.
TASK = the user wants the video edited, trimmed, cut, reordered, or otherwise modified in any way - including polite/indirect phrasing like "can you remove..." or "could you make...", which are still edit requests, not questions.

If in doubt, prefer TASK.`

// Classify decides whether prompt is a question or a task. Falls back to a
// deterministic keyword heuristic if the text model isn't configured or
// errors, same convention as intent.Parse.
func Classify(client *llmclient.Client, prompt string) (Kind, bool, error) {
	if !client.Enabled() {
		return mockClassify(prompt), true, nil
	}

	reply, err := client.Chat([]llmclient.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: prompt},
	}, 20)
	if err != nil {
		log.Printf("classify.Classify: NVIDIA API call failed, falling back to mock: %v", err)
		return mockClassify(prompt), true, nil
	}

	upper := strings.ToUpper(reply)
	switch {
	case strings.Contains(upper, "QUESTION"):
		return KindQuestion, false, nil
	case strings.Contains(upper, "TASK"):
		return KindTask, false, nil
	default:
		// Model didn't follow the one-word format - fall back rather than guess.
		log.Printf("classify.Classify: unrecognized model reply %q, falling back to mock", reply)
		return mockClassify(prompt), true, nil
	}
}

// taskVerbs are checked before question heuristics: phrasing like "can you
// remove the silence?" is a question grammatically but a task in intent, so
// an edit verb anywhere in the message wins regardless of a trailing "?".
var taskVerbs = []string{
	"remove", "keep only", "keep the", "keep just", "trim", "cut", "delete",
	"make it", "make this", "create a", "build a", "build the", "focus on",
	"isolate", "extract", "reorder", "start with", "end with", "improve",
	"speed up", "slow down", "shorten", "make shorter", "cut down",
}

var questionStarters = []string{
	"how many", "how much", "how long", "what", "who", "when", "where", "why",
	"is there", "are there", "does", "did", "can you tell", "could you tell",
	"do you know", "which",
}

func mockClassify(prompt string) Kind {
	lower := strings.ToLower(strings.TrimSpace(prompt))

	for _, v := range taskVerbs {
		if strings.Contains(lower, v) {
			return KindTask
		}
	}
	for _, q := range questionStarters {
		if strings.HasPrefix(lower, q) || strings.Contains(lower, q) {
			return KindQuestion
		}
	}
	if strings.HasSuffix(lower, "?") {
		return KindQuestion
	}
	return KindTask
}
