package main

import (
	"log"
	"os"

	"go_final/pkg/db"
	"go_final/pkg/server"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Println(err)
		}
	}()

	err = server.Run()
	if err != nil {
		log.Fatal(err)
	}
}
