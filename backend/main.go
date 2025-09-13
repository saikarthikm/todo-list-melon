package main

import (
	"back-end/api"
	"log"
	"net/http"
)

func main() {
	srv := api.NewServer()
	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", api.EnableCors(srv.Router)))
}


