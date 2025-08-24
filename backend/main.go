package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	fmt.Fprintf(w, "Hello from Go Backend!")
}

func main() {
	http.HandleFunc("/hello", helloHandler)

	fmt.Println(("Go server listening on :8088"))
	log.Fatal(http.ListenAndServe(":8088", nil))
}
