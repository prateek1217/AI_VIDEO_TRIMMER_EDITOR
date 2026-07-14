// Package api exposes the HTTP surface the frontend talks to: upload,
// ingestion status polling, chat (the prompt -> edit pipeline), and video
// file serving.
package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"trimengine/internal/classify"
	"trimengine/internal/config"
	"trimengine/internal/idgen"
	"trimengine/internal/intent"
	"trimengine/internal/llmclient"
	"trimengine/internal/mediaclient"
	"trimengine/internal/model"
	"trimengine/internal/qa"
	"trimengine/internal/router"
	"trimengine/internal/session"
)

type Server struct {
	Cfg   config.Config
	Store *session.Store
	Text  *llmclient.Client
	Media *mediaclient.Client
}

func NewServer(cfg config.Config) *Server {
	return &Server{
		Cfg:   cfg,
		Store: session.NewStore(),
		Text:  llmclient.New(cfg.NvidiaAPIBaseURL, cfg.TextAPIKey, cfg.TextModel),
		Media: mediaclient.New(cfg.PythonWorkerURL),
	}
}

func withCORS(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}
		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func RegisterRoutes(mux *http.ServeMux, s *Server) {
	mux.HandleFunc("POST /api/upload", withCORS(s.handleUpload))
	mux.HandleFunc("GET /api/session/{id}/status", withCORS(s.handleSessionStatus))
	mux.HandleFunc("GET /api/session/{id}/segments", withCORS(s.handleSessionSegments))
	mux.HandleFunc("POST /api/chat", withCORS(s.handleChat))
	mux.HandleFunc("POST /api/session/{id}/restore", withCORS(s.handleRestoreSegments))
	mux.HandleFunc("GET /api/video/{sessionID}/original", withCORS(s.handleVideoOriginal))
	mux.HandleFunc("GET /api/video/{sessionID}/output/{turn}", withCORS(s.handleVideoOutput))
	mux.HandleFunc("OPTIONS /", withCORS(func(w http.ResponseWriter, r *http.Request) {}))
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 30); err != nil { // up to 1GiB
		writeErr(w, http.StatusBadRequest, "failed to parse upload: "+err.Error())
		return
	}
	file, header, err := r.FormFile("video")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "missing 'video' file field")
		return
	}
	defer file.Close()

	sessionID := idgen.New()
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".mp4"
	}
	videoPath := filepath.Join(s.Cfg.UploadDir, sessionID+ext)

	out, err := os.Create(videoPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to save upload: "+err.Error())
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		writeErr(w, http.StatusInternalServerError, "failed to save upload: "+err.Error())
		return
	}
	out.Close()

	s.Store.Create(sessionID, videoPath)
	go s.runIngest(sessionID, videoPath)

	writeJSON(w, http.StatusOK, map[string]string{"session_id": sessionID})
}

func (s *Server) runIngest(sessionID, videoPath string) {
	jobID, err := s.Media.StartIngest(videoPath)
	if err != nil {
		s.Store.Update(sessionID, func(sess *session.Session) {
			sess.IngestStatus = "error"
			sess.IngestError = "could not reach media worker: " + err.Error()
		})
		return
	}
	s.Store.Update(sessionID, func(sess *session.Session) { sess.IngestJobID = jobID })

	for {
		time.Sleep(1500 * time.Millisecond)
		st, err := s.Media.IngestStatus(jobID)
		if err != nil {
			s.Store.Update(sessionID, func(sess *session.Session) {
				sess.IngestStatus = "error"
				sess.IngestError = err.Error()
			})
			return
		}
		if st.Status == "running" {
			continue
		}
		if st.Status == "error" {
			s.Store.Update(sessionID, func(sess *session.Session) {
				sess.IngestStatus = "error"
				sess.IngestError = st.Error
			})
			return
		}
		table, err := s.Media.IngestResult(jobID)
		if err != nil {
			s.Store.Update(sessionID, func(sess *session.Session) {
				sess.IngestStatus = "error"
				sess.IngestError = err.Error()
			})
			return
		}
		s.Store.Update(sessionID, func(sess *session.Session) {
			sess.IngestStatus = "done"
			sess.SegmentTable = table
		})
		return
	}
}

func (s *Server) handleSessionStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, ok := s.Store.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": sess.IngestStatus,
		"error":  sess.IngestError,
	})
}

// handleSessionSegments exposes the raw per-video segment table (transcript,
// visual captions/tags, silence, scene type, etc. per segment) so it's
// possible to see exactly what perception data every prompt is being
// resolved against - including whether it's real model output or the
// deterministic ASR/vision mock placeholders (meta.asr_mock/vision_mock).
type segmentsResponse struct {
	model.SegmentTable
	ExcludedSegmentIDs []string `json:"excluded_segment_ids"`
}

func (s *Server) handleSessionSegments(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, ok := s.Store.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown session")
		return
	}
	excluded := make([]string, 0, len(sess.ExcludedSegmentIDs))
	for segID := range sess.ExcludedSegmentIDs {
		excluded = append(excluded, segID)
	}
	writeJSON(w, http.StatusOK, segmentsResponse{SegmentTable: sess.SegmentTable, ExcludedSegmentIDs: excluded})
}

type chatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

type chatResponse struct {
	Reply           string   `json:"reply"`
	Warnings        []string `json:"warnings"`
	OutputVideo     string   `json:"output_video,omitempty"`
	MockNotice      string   `json:"mock_notice,omitempty"`
	IngestionNotice string   `json:"ingestion_notice,omitempty"`
}

// ingestionMockNotice warns when this reply/edit was resolved without a real
// speech transcript and/or real visual captions, so a confident but wrong
// answer/edit reads as an honest data gap instead of a model failure.
// ASRMock no longer means "placeholder text was substituted" - transcripts
// are never fabricated. It means no real transcript exists for this video
// (no audio/speech detected, or speech-to-text isn't wired up), so edits and
// answers rely entirely on visual analysis.
func ingestionMockNotice(meta model.SegmentTableMeta) string {
	switch {
	case meta.ASRMock && meta.VisionMock:
		return "no speech transcript is available for this video (no audio/speech detected, or speech-to-text isn't wired up yet), and visual analysis is running in mock/placeholder mode (add NVIDIA_VISION_API_KEY) - this reply is not grounded in the actual footage"
	case meta.ASRMock:
		return "no speech transcript is available for this video (no audio/speech detected, or speech-to-text isn't wired up yet) - edits and answers rely entirely on visual analysis of the footage"
	case meta.VisionMock:
		return "visual captions/tags are placeholders (add NVIDIA_VISION_API_KEY) - visual content is not grounded in the actual footage"
	default:
		return ""
	}
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sess, ok := s.Store.Get(req.SessionID)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown session")
		return
	}
	if sess.IngestStatus != "done" {
		writeErr(w, http.StatusConflict, fmt.Sprintf("video still processing (status: %s)", sess.IngestStatus))
		return
	}

	ingestionNotice := ingestionMockNotice(sess.SegmentTable.Meta)

	kind, kindIsMock, err := classify.Classify(s.Text, req.Message)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "message classification failed: "+err.Error())
		return
	}

	if kind == classify.KindQuestion {
		answer, answerIsMock, err := qa.Answer(s.Text, req.Message, sess.SegmentTable)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to answer question: "+err.Error())
			return
		}
		resp := chatResponse{Reply: answer, IngestionNotice: ingestionNotice}
		if kindIsMock || answerIsMock {
			resp.MockNotice = "text model not configured yet - used a rule-based fallback"
		}
		turn := session.ChatTurn{Prompt: req.Message, Reply: resp.Reply}
		s.Store.Update(req.SessionID, func(sess *session.Session) { sess.History = append(sess.History, turn) })
		writeJSON(w, http.StatusOK, resp)
		return
	}

	plan, isMock, err := intent.Parse(s.Text, req.Message)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "intent parsing failed: "+err.Error())
		return
	}

	if plan.ClarificationNeeded {
		turn := session.ChatTurn{Prompt: req.Message, Reply: plan.ClarificationQuestion}
		s.Store.Update(req.SessionID, func(sess *session.Session) { sess.History = append(sess.History, turn) })
		writeJSON(w, http.StatusOK, chatResponse{Reply: plan.ClarificationQuestion})
		return
	}

	result := router.Resolve(s.Text, plan, sess.SegmentTable, sess.ExcludedSegmentIDs)

	resp := chatResponse{Warnings: result.Warnings, IngestionNotice: ingestionNotice}
	if isMock {
		resp.MockNotice = "text model not configured yet - used a rule-based fallback compiler"
	}

	if len(result.EDL) == 0 {
		resp.Reply = "I couldn't produce a valid edit for that request: " + strings.Join(result.Warnings, "; ")
		turn := session.ChatTurn{Prompt: req.Message, Reply: resp.Reply, Warnings: result.Warnings}
		s.Store.Update(req.SessionID, func(sess *session.Session) { sess.History = append(sess.History, turn) })
		writeJSON(w, http.StatusOK, resp)
		return
	}

	aspect := aspectForStyle(plan.GlobalConstraints.Style)

	turnIndex := len(sess.History)
	outputPath := filepath.Join(s.Cfg.OutputDir, fmt.Sprintf("%s_%d.mp4", req.SessionID, turnIndex))
	if _, err := s.Media.Render(sess.VideoPath, result.EDL, outputPath, aspect); err != nil {
		writeErr(w, http.StatusInternalServerError, "render failed: "+err.Error())
		return
	}

	resp.Reply = fmt.Sprintf("Done - %s. Kept ~%.1fs across %d clip(s).", result.Explanation, result.KeptSeconds, len(result.EDL))
	resp.OutputVideo = fmt.Sprintf("/api/video/%s/output/%d", req.SessionID, turnIndex)

	turn := session.ChatTurn{Prompt: req.Message, Reply: resp.Reply, Warnings: result.Warnings, OutputVideo: outputPath}
	newExcluded := excludedFromKept(sess.SegmentTable, result.KeptSegmentIDs)
	s.Store.Update(req.SessionID, func(sess *session.Session) {
		sess.History = append(sess.History, turn)
		sess.ExcludedSegmentIDs = newExcluded
		sess.LastAspect = aspect
	})

	writeJSON(w, http.StatusOK, resp)
}

// aspectForStyle derives a render-time aspect ratio from a style constraint -
// "tiktok"/"reels" imply the short vertical format those platforms are
// native to; every other style (or none) leaves the source aspect alone.
func aspectForStyle(style string) string {
	if style == "tiktok" || style == "reels" {
		return "9:16"
	}
	return ""
}

// excludedFromKept computes the full set of currently-excluded segment IDs
// given which IDs survived the most recent resolve - i.e. every segment in
// the table that isn't in keptIDs. Recomputing the full set (rather than
// incrementally unioning newly-removed IDs) keeps it correct even though
// router.Resolve already folds prior exclusions into its own resolution.
func excludedFromKept(table model.SegmentTable, keptIDs map[string]bool) map[string]bool {
	excluded := make(map[string]bool, len(table.Segments))
	for _, s := range table.Segments {
		if !keptIDs[s.ID] {
			excluded[s.ID] = true
		}
	}
	return excluded
}

type restoreRequest struct {
	SegmentIDs []string `json:"segment_ids"`
}

// handleRestoreSegments removes the given segment IDs from a session's
// cumulative exclusion set - "add this back" - and re-renders immediately
// using an empty EditPlan, so the only thing driving the cut is whatever
// remains in ExcludedSegmentIDs after the restore. This reuses the normal
// turn/history/video-serving machinery instead of a bespoke code path.
func (s *Server) handleRestoreSegments(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, ok := s.Store.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown session")
		return
	}
	if sess.IngestStatus != "done" {
		writeErr(w, http.StatusConflict, fmt.Sprintf("video still processing (status: %s)", sess.IngestStatus))
		return
	}

	var req restoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.SegmentIDs) == 0 {
		writeErr(w, http.StatusBadRequest, "invalid request body: expected {\"segment_ids\": [...]}")
		return
	}

	restoreSet := make(map[string]bool, len(req.SegmentIDs))
	for _, segID := range req.SegmentIDs {
		restoreSet[segID] = true
	}
	excludedAfterRestore := make(map[string]bool, len(sess.ExcludedSegmentIDs))
	for segID := range sess.ExcludedSegmentIDs {
		if !restoreSet[segID] {
			excludedAfterRestore[segID] = true
		}
	}

	result := router.Resolve(s.Text, model.EditPlan{}, sess.SegmentTable, excludedAfterRestore)

	resp := chatResponse{Warnings: result.Warnings}
	if len(result.EDL) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "restoring that segment would leave an empty video")
		return
	}

	turnIndex := len(sess.History)
	outputPath := filepath.Join(s.Cfg.OutputDir, fmt.Sprintf("%s_%d.mp4", id, turnIndex))
	if _, err := s.Media.Render(sess.VideoPath, result.EDL, outputPath, sess.LastAspect); err != nil {
		writeErr(w, http.StatusInternalServerError, "render failed: "+err.Error())
		return
	}

	resp.Reply = fmt.Sprintf("Restored %d segment(s). Kept ~%.1fs across %d clip(s).", len(req.SegmentIDs), result.KeptSeconds, len(result.EDL))
	resp.OutputVideo = fmt.Sprintf("/api/video/%s/output/%d", id, turnIndex)

	turn := session.ChatTurn{Prompt: fmt.Sprintf("(restore %s)", strings.Join(req.SegmentIDs, ", ")), Reply: resp.Reply, Warnings: result.Warnings, OutputVideo: outputPath}
	newExcluded := excludedFromKept(sess.SegmentTable, result.KeptSegmentIDs)
	s.Store.Update(id, func(sess *session.Session) {
		sess.History = append(sess.History, turn)
		sess.ExcludedSegmentIDs = newExcluded
	})

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleVideoOriginal(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("sessionID")
	sess, ok := s.Store.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown session")
		return
	}
	http.ServeFile(w, r, sess.VideoPath)
}

func (s *Server) handleVideoOutput(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("sessionID")
	turnStr := r.PathValue("turn")
	sess, ok := s.Store.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown session")
		return
	}
	var idx int
	if _, err := fmt.Sscanf(turnStr, "%d", &idx); err != nil || idx < 0 || idx >= len(sess.History) {
		writeErr(w, http.StatusNotFound, "unknown turn")
		return
	}
	path := sess.History[idx].OutputVideo
	if path == "" {
		writeErr(w, http.StatusNotFound, "no output video for that turn")
		return
	}
	http.ServeFile(w, r, path)
}

func LogRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		h.ServeHTTP(w, r)
	})
}
