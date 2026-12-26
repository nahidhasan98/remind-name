package feedback

import (
	"testing"
	"time"
)

func TestRecentFeedback(t *testing.T) {
	recent := newRecentFeedback()
	now := time.Now()
	data := &Feedback{Name: "a", Email: "a@example.com", Feedback: "hi"}
	other := &Feedback{Name: "a", Email: "a@example.com", Feedback: "hello"}

	if !recent.claim(data, now) {
		t.Fatal("first submission rejected")
	}
	if recent.claim(data, now.Add(time.Second)) {
		t.Fatal("repeat accepted")
	}
	if !recent.claim(other, now) {
		t.Fatal("different feedback rejected")
	}
	if !recent.claim(data, now.Add(duplicateWindow)) {
		t.Fatal("rejected after the window passed")
	}
	recent.release(data)
	if !recent.claim(data, now.Add(duplicateWindow)) {
		t.Fatal("rejected after release")
	}
}
