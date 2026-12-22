// Command scoreboard-server runs the scoreboard API.
package main

import (
	"log"
	"net/http"

	"github.com/raqolbi/go-scoreboard/internal/api"
	"github.com/raqolbi/go-scoreboard/internal/store"
)

func main() {
	app := api.New(store.NewMemory())
	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", app.Handler()))
}
