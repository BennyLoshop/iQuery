package session

import (
	"crypto/subtle"
	"sync"
	"time"

	"iquery/internal/signutil"
)

type Store struct {
	mu       sync.Mutex
	sessions map[string]*session
}

type session struct {
	id            string
	reqKey        []byte
	respKey       []byte
	auth          bool
	username      string
	proofHash     []byte
	expiresAt     time.Time
	idleExpiresAt time.Time
	seen          map[string]int64
}

type View struct {
	ID        string
	ReqKey    []byte
	RespKey   []byte
	Auth      bool
	Username  string
	ProofHash []byte
	ExpiresAt time.Time
}

func NewStore() *Store {
	return &Store{sessions: make(map[string]*session)}
}

func (s *Store) Create(reqKey, respKey []byte, idleTTL, absoluteTTL time.Duration, now time.Time) (string, time.Time, error) {
	id, err := signutil.RandomToken(24)
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt := now.Add(absoluteTTL)
	idleExpiresAt := now.Add(idleTTL)
	if idleExpiresAt.After(expiresAt) {
		idleExpiresAt = expiresAt
	}
	s.mu.Lock()
	s.pruneLocked(now)
	s.sessions[id] = &session{
		id:            id,
		reqKey:        append([]byte(nil), reqKey...),
		respKey:       append([]byte(nil), respKey...),
		expiresAt:     expiresAt,
		idleExpiresAt: idleExpiresAt,
		seen:          make(map[string]int64),
	}
	s.mu.Unlock()
	return id, expiresAt, nil
}

func (s *Store) Lookup(id string, now time.Time) (View, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.sessions[id]
	if !ok {
		return View{}, false
	}
	if !now.Before(ss.expiresAt) || !now.Before(ss.idleExpiresAt) {
		delete(s.sessions, id)
		return View{}, false
	}
	return View{
		ID:        ss.id,
		ReqKey:    append([]byte(nil), ss.reqKey...),
		RespKey:   append([]byte(nil), ss.respKey...),
		Auth:      ss.auth,
		Username:  ss.username,
		ProofHash: append([]byte(nil), ss.proofHash...),
		ExpiresAt: ss.expiresAt,
	}, true
}

// AcceptNonce records a request nonce. It returns false for a replayed nonce.
func (s *Store) AcceptNonce(id, nonce string, now time.Time, ttl time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.sessions[id]
	if !ok {
		return false
	}
	nowMs := now.UnixMilli()
	for key, expiry := range ss.seen {
		if expiry <= nowMs {
			delete(ss.seen, key)
		}
	}
	if _, exists := ss.seen[nonce]; exists {
		return false
	}
	ss.seen[nonce] = now.Add(ttl).UnixMilli()
	return true
}

func (s *Store) Touch(id string, now time.Time, idleTTL time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.sessions[id]
	if !ok {
		return
	}
	next := now.Add(idleTTL)
	if next.After(ss.expiresAt) {
		next = ss.expiresAt
	}
	ss.idleExpiresAt = next
}

func (s *Store) SetAuth(id, username string, proofHash []byte, idleTTL, absoluteTTL time.Duration, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.sessions[id]
	if !ok {
		return false
	}
	if !now.Before(ss.expiresAt) || !now.Before(ss.idleExpiresAt) {
		delete(s.sessions, id)
		return false
	}
	ss.auth = true
	ss.username = username
	ss.proofHash = append([]byte(nil), proofHash...)
	ss.expiresAt = now.Add(absoluteTTL)
	ss.idleExpiresAt = now.Add(idleTTL)
	if ss.idleExpiresAt.After(ss.expiresAt) {
		ss.idleExpiresAt = ss.expiresAt
	}
	return true
}

func (s *Store) ClearAuth(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ss, ok := s.sessions[id]; ok {
		ss.auth = false
		ss.username = ""
		ss.proofHash = nil
	}
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	delete(s.sessions, id)
	s.mu.Unlock()
}

func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sessions)
}

func (s *Store) pruneLocked(now time.Time) {
	for id, ss := range s.sessions {
		if !now.Before(ss.expiresAt) || !now.Before(ss.idleExpiresAt) {
			delete(s.sessions, id)
		}
	}
}

func ProofMatches(expected, actual []byte) bool {
	return len(expected) > 0 && len(expected) == len(actual) && subtle.ConstantTimeCompare(expected, actual) == 1
}

// ReplayCache is a small in-memory nonce cache used before a session exists.
type ReplayCache struct {
	mu   sync.Mutex
	seen map[string]int64
}

func NewReplayCache() *ReplayCache {
	return &ReplayCache{seen: make(map[string]int64)}
}

func (r *ReplayCache) Use(nonce string, now time.Time, ttl time.Duration) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	nowMs := now.UnixMilli()
	for key, expiry := range r.seen {
		if expiry <= nowMs {
			delete(r.seen, key)
		}
	}
	if _, exists := r.seen[nonce]; exists {
		return false
	}
	r.seen[nonce] = now.Add(ttl).UnixMilli()
	return true
}
