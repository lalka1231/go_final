package server

import (
	"fmt"
	"net/http"
	"os"

	"go_final/pkg/api"
)

const defaultPort = "7540"

func Run() error {

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	api.Init()

	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	addr := ":" + port

	fmt.Println("Server started on", addr)

	return http.ListenAndServe(addr, nil)
}
