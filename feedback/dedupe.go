package feedback

import (
	"sync"
	"time"
)

// duplicateWindow is how long an identical feedback is treated as a repeat.
const duplicateWindow = time.Minute

type feedbackKey struct {
	name, email, feedback string
}

// recentFeedback remembers feedback submitted within duplicateWindow.
type recentFeedback struct {
	mu   sync.Mutex
	seen map[feedbackKey]time.Time
}

func newRecentFeedback() *recentFeedback {
	return &recentFeedback{seen: make(map[feedbackKey]time.Time)}
}

func keyOf(data *Feedback) feedbackKey {
	return feedbackKey{data.Name, data.Email, data.Feedback}
}

// claim records the feedback and reports whether it is new.
func (r *recentFeedback) claim(data *Feedback, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	for key, at := range r.seen {
		if now.Sub(at) >= duplicateWindow {
			delete(r.seen, key)
		}
	}

	key := keyOf(data)
	if _, exists := r.seen[key]; exists {
		return false
	}
	r.seen[key] = now
	return true
}

// release forgets the feedback, so that it can be submitted again after a failure.
func (r *recentFeedback) release(data *Feedback) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.seen, keyOf(data))
}
