package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

var apiBase string

func proxy(w http.ResponseWriter, r *http.Request) {
	url := apiBase + r.URL.Path
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, "api unreachable: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func main() {
	apiBase = os.Getenv("API_URL")
	if apiBase == "" {
		apiBase = "http://api:3000"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"service":"gateway","status":"ok","api":"%s","routes":["/health","/hit","/hits"]}`, apiBase)
	})
	http.HandleFunc("/health", proxy)
	http.HandleFunc("/hit", proxy)
	http.HandleFunc("/hits", proxy)

	fmt.Printf("gateway listening on :%s → %s\n", port, apiBase)
	http.ListenAndServe(":"+port, nil)
}
