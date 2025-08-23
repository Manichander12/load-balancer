package main

import (
	"fmt"
	"net/http"
)

func StartBackendServer1() {
	mux := http.NewServeMux()
	mux.HandleFunc("/",func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Response from Server 1")
	})
	fmt.Println("Server 1 running on port 8083")
	http.ListenAndServe(":8083",mux)
}
