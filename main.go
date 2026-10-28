package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"
)

func main() {
	to := flag.String("to", "", "learner email")
	course := flag.String("course", "", "course name")
	deadline := flag.String("deadline", "", "RFC3339 learner deadline")
	flag.Parse()
	if *to == "" || *course == "" || *deadline == "" {
		log.Fatal("usage: go run . -to learner@example.edu -course Algebra -deadline 2026-12-01T17:00:00Z")
	}
	due, err := time.Parse(time.RFC3339, *deadline)
	if err != nil {
		log.Fatal(err)
	}
	client, err := NewInfraiClient()
	if err != nil {
		log.Fatal(err)
	}
	suppressed, err := client.SuppressionCheck(context.Background(), *to)
	if err != nil {
		log.Fatal(err)
	}
	decision := decideDelivery(DeliveryRequest{LearnerEmail: *to, Course: *course, Deadline: due}, suppressed, time.Now())
	fmt.Printf("course=%q learner=%s decision=%s\n", *course, *to, decision.Reason)
	if !decision.Send {
		return
	}
	id, err := client.Send(context.Background(), *to, "Course deadline reminder: "+*course, "Your course deadline is "+due.Format(time.RFC3339)+".")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("message_id=" + id)
}
