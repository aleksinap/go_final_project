package server

import (
	"log"
	"net/http"
)

func Run() {
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	log.Fatal(http.ListenAndServe(":7540", nil))
}
