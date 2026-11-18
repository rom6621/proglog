package main

import (
	"log"

	"github.com/rom6621/proglog/internal/server"
)

func main() {
	srv := server.NewHTTPServer(":8989")
	log.Fatal(srv.ListenAndServe())
}
