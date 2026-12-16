// Command web serves the page for asking questions and passes each question
// on to Auto Ontology.
package main

import (
	_ "embed"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

//go:embed index.html
var page []byte

func main() {
	backend, err := url.Parse(os.Getenv("BACKEND_URL"))
	if err != nil || backend.Host == "" {
		log.Fatal("BACKEND_URL is not set correctly")
	}
	ask := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(backend)
			r.Out.URL.Path = "/api/chat/completions" // the only address the page can reach
			r.Out.URL.RawQuery = ""
		},
		FlushInterval: -1, // show progress as it happens
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.Handle("POST /ask", ask)
	log.Print("question page is running on port 8090")
	log.Fatal(http.ListenAndServe(":8090", mux))
}
