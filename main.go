package main

import (
	"log"

	"aleksinap/go_final_project/pkg/api"
	"aleksinap/go_final_project/pkg/db"
	"aleksinap/go_final_project/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}
	defer db.DB.Close()

	api.Init()

	server.Run()
}
