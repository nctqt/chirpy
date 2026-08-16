package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("."))
	mux.Handle("/assets/", fileServer)
	mux.Handle(
		"/app/",
		http.StripPrefix("/app", fileServer),
	)

	mux.HandleFunc("GET /healthz", readinessHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("Server running at http://localhost:8080")
	err := server.ListenAndServe()
	if err != nil {
		fmt.Printf("Server failed to start: %v", err)
	}

}
