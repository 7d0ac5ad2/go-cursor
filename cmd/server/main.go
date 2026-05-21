package main

import (
	"log"
	"net/http"

	"go-cursor/hello/internal/handler"
)

const addr = ":8080"

func main() {
	mux := http.NewServeMux()
	handler.Register(mux)

	log.Printf("Сервер: http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
