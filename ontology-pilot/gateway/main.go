// Command modelgateway lets Auto Ontology use small models that run locally
// in Docker Model Runner. It sits between the two and adapts four things:
//
//   - Vector size. Auto Ontology's tables are fixed at 2048 numbers per vector.
//     Shorter vectors are filled up with zeros, which leaves the cosine
//     similarity between any two of them unchanged.
//   - Embedding prompts. Auto Ontology says whether a text is a stored passage
//     or a search query; EmbeddingGemma expects that written into the text.
//   - Chat settings. Temperature 0 for steadier answers, and no hidden
//     "thinking" text, which would use up the output limit.
//   - Search options. The agent's "retrieve" tool has optional filters that a
//     small model sets wrongly, after which its correct SQL is refused. They
//     are hidden, so every search uses the defaults.
//
// It is not needed with NVIDIA's hosted models.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const vectorSize = 2048

type gateway struct {
	upstream, chatModel, embedModel string
	http                            *http.Client
}

func main() {
	g := &gateway{
		upstream:   strings.TrimRight(os.Getenv("MODEL_RUNNER_URL"), "/"),
		chatModel:  os.Getenv("LOCAL_CHAT_MODEL"),
		embedModel: os.Getenv("LOCAL_EMBED_MODEL"),
		http:       &http.Client{Timeout: 15 * time.Minute},
	}
	if g.upstream == "" || g.chatModel == "" || g.embedModel == "" {
		log.Fatal("MODEL_RUNNER_URL, LOCAL_CHAT_MODEL and LOCAL_EMBED_MODEL must be set")
	}
	log.Printf("model gateway: chat=%s embeddings=%s", g.chatModel, g.embedModel)
	log.Fatal(http.ListenAndServe(":8080", g.routes()))
}

func (g *gateway) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/chat/completions", g.chat)
	mux.HandleFunc("POST /v1/embeddings", g.embeddings)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	return mux
}

func (g *gateway) chat(w http.ResponseWriter, r *http.Request) {
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	body["model"] = g.chatModel
	body["chat_template_kwargs"] = map[string]any{"enable_thinking": false}
	if _, set := body["temperature"]; !set {
		body["temperature"] = 0
	}
	if limit, set := body["max_completion_tokens"]; set {
		body["max_tokens"] = limit
		delete(body, "max_completion_tokens")
	}
	hideSearchFilters(body["tools"])
	resp, err := g.send(r, "/chat/completions", body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(flushing{w}, resp.Body)
}

// hideSearchFilters removes the optional filters from the "retrieve" tool.
func hideSearchFilters(tools any) {
	list, _ := tools.([]any)
	for _, item := range list {
		tool, _ := item.(map[string]any)
		function, _ := tool["function"].(map[string]any)
		if function["name"] != "retrieve" {
			continue
		}
		parameters, _ := function["parameters"].(map[string]any)
		properties, _ := parameters["properties"].(map[string]any)
		delete(properties, "kinds")
		delete(properties, "purpose")
	}
}

func (g *gateway) embeddings(w http.ResponseWriter, r *http.Request) {
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	texts, err := prompts(body["input"], body["input_type"])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := g.send(r, "/embeddings", map[string]any{"model": g.embedModel, "input": texts})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", "application/json")
	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
		return
	}
	var out struct {
		Object string `json:"object"`
		Model  string `json:"model"`
		Data   []struct {
			Object    string    `json:"object"`
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
		Usage json.RawMessage `json:"usage,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		http.Error(w, "unreadable embedding response: "+err.Error(), http.StatusBadGateway)
		return
	}
	for i := range out.Data {
		padded, err := pad(out.Data[i].Embedding)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		out.Data[i].Embedding = padded
	}
	_ = json.NewEncoder(w).Encode(out)
}

// prompts adds the instruction EmbeddingGemma was trained with.
func prompts(input, inputType any) ([]string, error) {
	prefix := "title: none | text: "
	if inputType == "query" {
		prefix = "task: search result | query: "
	}
	switch v := input.(type) {
	case string:
		return []string{prefix + v}, nil
	case []any:
		out := make([]string, len(v))
		for i, item := range v {
			text, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("input[%d] is not text", i)
			}
			out[i] = prefix + text
		}
		return out, nil
	}
	return nil, fmt.Errorf("input must be text or a list of texts")
}

// pad fills a vector with zeros up to the size Auto Ontology stores.
func pad(v []float64) ([]float64, error) {
	if len(v) == 0 || len(v) > vectorSize {
		return nil, fmt.Errorf("model returned a vector of %d numbers; need 1 to %d", len(v), vectorSize)
	}
	return append(v, make([]float64, vectorSize-len(v))...), nil
}

func readBody(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20))
	decoder.UseNumber()
	var body map[string]any
	if err := decoder.Decode(&body); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return nil, false
	}
	return body, true
}

func (g *gateway) send(r *http.Request, path string, body any) (*http.Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, g.upstream+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	resp, err := g.http.Do(req)
	if err == nil {
		log.Printf("%s -> %d, first byte after %s", path, resp.StatusCode, time.Since(start).Round(time.Millisecond))
	}
	return resp, err
}

// flushing passes streamed answers on as they arrive.
type flushing struct{ http.ResponseWriter }

func (f flushing) Write(p []byte) (int, error) {
	n, err := f.ResponseWriter.Write(p)
	if fl, ok := f.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
	return n, err
}
