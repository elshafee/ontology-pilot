package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/sdk/activity"
)

// Steps holds the work that touches the outside world.
type Steps struct {
	Backend, Ingestion string
	ShopPassword       string
	DB                 *pgxpool.Pool // Auto Ontology's own database, only read here
}

type Term struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Question struct{ Text, Expected string }

type Answer struct {
	Question, Expected, Got, SQL string
	Correct                      bool
}

// ReadDatabase connects the shop database and waits until it is fully read.
func (s *Steps) ReadDatabase(ctx context.Context) error {
	var known struct {
		Data []struct {
			Name string `json:"database_name"`
		} `json:"data"`
	}
	if err := call(ctx, "GET", s.Backend+"/api/connections", nil, &known); err != nil {
		return err
	}
	var err error
	if len(known.Data) > 0 { // already connected by an earlier run: read again
		err = call(ctx, "POST", s.Ingestion+"/ingest", map[string]any{"database": "shop"}, nil)
	} else {
		err = call(ctx, "POST", s.Backend+"/api/connections", map[string]any{"connection": map[string]any{
			"type": "postgresql", "host": "postgres", "port": "5432",
			"user": "shop_reader", "password": s.ShopPassword, "database": "shop",
		}}, nil)
	}
	if err != nil {
		return err
	}
	// Auto Ontology reads in the background and reports errors only in its log,
	// so check the result: every table and column must have a search entry.
	return wait(ctx, 10*time.Minute, func() (bool, error) {
		var ready bool
		if err := s.DB.QueryRow(ctx, `SELECT to_regclass('vdb.data_objects_layer') IS NOT NULL`).Scan(&ready); err != nil || !ready {
			return false, err
		}
		var found, indexed int
		err := s.DB.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM catalog_table) + (SELECT count(*) FROM catalog_column),
			(SELECT count(*) FROM vdb.data_objects_layer)`).Scan(&found, &indexed)
		return found > 0 && found == indexed, err
	})
}

// DraftOntology starts the AI drafting job, waits for it, and returns the terms.
func (s *Steps) DraftOntology(ctx context.Context) ([]Term, error) {
	type status struct {
		Running bool   `json:"running"`
		Success string `json:"last_success_at"`
		Failure string `json:"last_failure_at"`
	}
	url := s.Backend + "/api/semantic-compilation/"
	var before, now status
	if err := call(ctx, "GET", url+"status", nil, &before); err != nil {
		return nil, err
	}
	if !before.Running {
		if err := call(ctx, "POST", url+"trigger", nil, nil); err != nil {
			return nil, err
		}
	}
	err := wait(ctx, 50*time.Minute, func() (bool, error) {
		now = status{}
		if err := call(ctx, "GET", url+"status", nil, &now); err != nil {
			return false, err
		}
		if now.Failure != "" && now.Failure != before.Failure {
			return false, errors.New("drafting failed, see: docker compose logs ingestion-service")
		}
		return !now.Running && now.Success != before.Success, nil
	})
	if err != nil {
		return nil, err
	}
	var page struct {
		Terms []Term `json:"terms"`
	}
	err = call(ctx, "GET", s.Backend+"/api/terms", nil, &page)
	if err == nil && len(page.Terms) == 0 {
		err = errors.New("the draft has no terms")
	}
	return page.Terms, err
}

// AskQuestion asks in plain English and compares the first result row with the
// known answer.
func (s *Steps) AskQuestion(ctx context.Context, q Question) (Answer, error) {
	a := Answer{Question: q.Text, Expected: q.Expected}
	body, err := send(ctx, "POST", s.Backend+"/api/chat/completions", map[string]any{"question": q.Text, "target_db": "shop"})
	if err != nil {
		return a, err
	}
	defer body.Close()

	// The reply is a stream of events; the "result" event holds the answer.
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, 16<<20)
	for lines.Scan() {
		activity.RecordHeartbeat(ctx)
		data, ok := strings.CutPrefix(lines.Text(), "data: ")
		if !ok || data == "[DONE]" {
			continue
		}
		var event struct {
			Type, Message string
			Answer        struct {
				SQL  string          `json:"sql_code"`
				Text string          `json:"response"`
				Rows json.RawMessage `json:"sql_response_from_db"`
			}
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return a, err
		}
		switch event.Type {
		case "error":
			return a, errors.New(event.Message)
		case "result":
			a.SQL = event.Answer.SQL
			a.Got, a.Correct = check(event.Answer.Rows, q.Expected)
			if a.Got == "" {
				a.Got = event.Answer.Text
			}
			return a, nil
		}
	}
	return a, errors.Join(errors.New("no answer received"), lines.Err())
}

// CertifyTerms marks every term as approved. Doing it twice is harmless.
func (s *Steps) CertifyTerms(ctx context.Context, terms []Term) error {
	for _, t := range terms {
		activity.RecordHeartbeat(ctx)
		if err := call(ctx, "PATCH", s.Backend+"/api/terms/"+t.ID,
			map[string]any{"name_certified": true, "description_certified": true}, nil); err != nil {
			return err
		}
	}
	return nil
}

// check returns the first row and whether one of its values is the expected one.
// Auto Ontology sends the rows as a list holding one piece of JSON text.
func check(raw json.RawMessage, expected string) (string, bool) {
	var texts []string
	if json.Unmarshal(raw, &texts) != nil || len(texts) == 0 {
		return "", false
	}
	var rows []map[string]any
	if json.Unmarshal([]byte(texts[0]), &rows) != nil || len(rows) == 0 {
		return texts[0], false
	}
	first, _ := json.Marshal(rows[0])
	for _, value := range rows[0] {
		if fmt.Sprint(value) == expected {
			return string(first), true
		}
	}
	return string(first), false
}

// wait checks every 3 seconds until done, and tells Temporal it is still alive.
func wait(ctx context.Context, limit time.Duration, done func() (bool, error)) error {
	for end := time.Now().Add(limit); time.Now().Before(end); {
		activity.RecordHeartbeat(ctx)
		if ok, err := done(); ok || err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
	return fmt.Errorf("not finished after %s, see: docker compose logs ingestion-service", limit)
}

func call(ctx context.Context, method, url string, in, out any) error {
	body, err := send(ctx, method, url, in)
	if err != nil {
		return err
	}
	defer body.Close()
	if out == nil {
		return nil
	}
	return json.NewDecoder(body).Decode(out)
}

func send(ctx context.Context, method, url string, in any) (io.ReadCloser, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		defer resp.Body.Close()
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return nil, fmt.Errorf("%s %s: %s: %s", method, url, resp.Status, text)
	}
	return resp.Body, nil
}
