package main

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Result is what the workflow returns. It is visible in the Temporal page.
type Result struct {
	Status  string
	Terms   []Term
	Answers []Answer
	Correct int
}

// The correct answers were worked out with plain SQL on the sample data.
var questions = []Question{
	{"How many customers are from Germany?", "45"},
	{"How many orders were cancelled?", "81"},
	{"Which product category earned the most revenue (quantity times unit price) from completed orders?", "Laptops"},
}

// OntologyPilot: read the database, draft the ontology, test it, wait for a
// person to approve it, then certify it.
func OntologyPilot(ctx workflow.Context) (Result, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Hour,
		HeartbeatTimeout:    time.Minute, // restart a step that goes silent
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})
	var s *Steps
	var result Result

	// 1. Read tables and columns into Auto Ontology.
	if err := workflow.ExecuteActivity(ctx, s.ReadDatabase).Get(ctx, nil); err != nil {
		return result, err
	}
	// 2. Let the AI model draft the business terms.
	if err := workflow.ExecuteActivity(ctx, s.DraftOntology).Get(ctx, &result.Terms); err != nil {
		return result, err
	}
	// 3. Ask test questions and compare with the known answers.
	for _, q := range questions {
		var a Answer
		if err := workflow.ExecuteActivity(ctx, s.AskQuestion, q).Get(ctx, &a); err != nil {
			a = Answer{Question: q.Text, Expected: q.Expected, Got: "error: " + err.Error()}
		}
		if a.Correct {
			result.Correct++
		}
		result.Answers = append(result.Answers, a)
	}
	// 4. Wait for a person: signal "review" with true or false.
	var approved bool
	workflow.GetSignalChannel(ctx, "review").Receive(ctx, &approved)
	if !approved {
		result.Status = "rejected"
		return result, nil
	}
	// 5. Mark the terms as approved.
	if err := workflow.ExecuteActivity(ctx, s.CertifyTerms, result.Terms).Get(ctx, nil); err != nil {
		return result, err
	}
	result.Status = "approved and certified"
	return result, nil
}
