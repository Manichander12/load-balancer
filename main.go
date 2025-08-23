package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

var counter uint64
var backends = []string{
	"http://localhost:8083",
	"http://localhost:8082",
}

func main() {
	go StartBackendServer1()
	go StartBackendServer2()
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)
	log.Println("Load Balancer started on port 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	backend := getBackend()
	url, err := url.Parse(backend)
	if err != nil {
		http.Error(w, "Bad Backend URL", http.StatusInternalServerError)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(url)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
		log.Printf("Proxy error: %v", e)
		http.Error(w, "Backend not available", http.StatusBadGateway)
	}
	proxy.ServeHTTP(w, r)
}

// RoundRobin Load Balancer
func getBackend() string {
	idx := atomic.AddUint64(&counter, 1)
	return backends[idx%uint64(len(backends))]
}
