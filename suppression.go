package main

import "time"

type DeliveryRequest struct {
	LearnerEmail string
	Course       string
	Deadline     time.Time
}

type DeliveryDecision struct {
	Send   bool
	Reason string
}

func decideDelivery(request DeliveryRequest, suppressed bool, now time.Time) DeliveryDecision {
	if suppressed {
		return DeliveryDecision{Reason: "suppressed"}
	}
	if !now.Before(request.Deadline) {
		return DeliveryDecision{Reason: "deadline_passed"}
	}
	return DeliveryDecision{Send: true, Reason: "due"}
}
