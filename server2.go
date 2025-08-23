package main

import (
	"fmt"
	"net/http"
)

func StartBackendServer2() {
	mux := http.NewServeMux()
	mux.HandleFunc("/",func(w http.ResponseWriter, r *http.Request){
		fmt.Fprintln(w,"Response from Server 2")
	})
	fmt.Println("Server 2 running on port 8082")
	http.ListenAndServe(":8082",mux)
}