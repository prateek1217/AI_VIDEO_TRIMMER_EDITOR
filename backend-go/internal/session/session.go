// Package session holds per-upload state in memory: the source video, its
// segment table (built once), and the chat history. Each chat turn resolves
// its EditPlan against the same original segment table, but layered on top
// of every segment excluded by prior turns (ExcludedSegmentIDs) - so edits
// are cumulative across a session (turn 2's "remove happy life" builds on
// whatever turn 1 already cut) rather than each turn re-editing the
// pristine source from scratch.
package session

import (
	"sync"

	"trimengine/internal/model"
)

type ChatTurn struct {
	Prompt      string   `json:"prompt"`
	Reply       string   `json:"reply"`
	Warnings    []string `json:"warnings"`
	OutputVideo string   `json:"output_video,omitempty"`
}

type Session struct {
	ID                 string
	VideoPath          string
	IngestJobID        string
	IngestStatus       string // "running" | "done" | "error"
	IngestError        string
	SegmentTable       model.SegmentTable
	History            []ChatTurn
	ExcludedSegmentIDs map[string]bool // segment IDs cumulatively trimmed across all turns so far
	LastAspect         string          // aspect ratio ("9:16") from the most recent style-driven edit - reused on restore so a TikTok/Reels edit doesn't silently revert to the source aspect when a segment is restored
}

type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
}

func NewStore() *Store {
	return &Store{sessions: map[string]*Session{}}
}

func (s *Store) Create(id, videoPath string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := &Session{ID: id, VideoPath: videoPath, IngestStatus: "running", ExcludedSegmentIDs: map[string]bool{}}
	s.sessions[id] = sess
	return sess
}

func (s *Store) Get(id string) (*Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	return sess, ok
}

func (s *Store) Update(id string, fn func(*Session)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		fn(sess)
	}
}
