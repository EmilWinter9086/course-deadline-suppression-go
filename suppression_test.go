package main

import (
	"testing"
	"time"
)

func TestDecideDelivery(t *testing.T) {
	now := time.Date(2026, 10, 23, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		suppressed bool
		deadline   time.Time
		want       DeliveryDecision
	}{
		{"sends_before_deadline", false, now.Add(time.Hour), DeliveryDecision{Send: true, Reason: "due"}},
		{"holds_suppressed_learner", true, now.Add(time.Hour), DeliveryDecision{Reason: "suppressed"}},
		{"holds_after_deadline", false, now, DeliveryDecision{Reason: "deadline_passed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decideDelivery(DeliveryRequest{LearnerEmail: "learner@example.edu", Course: "Algebra", Deadline: tt.deadline}, tt.suppressed, now)
			if got != tt.want {
				t.Fatalf("decision = %#v, want %#v", got, tt.want)
			}
		})
	}
}
