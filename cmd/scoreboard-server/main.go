// Command scoreboard-server runs the scoreboard API.
package main

import (
	"log"
	"net/http"

	"github.com/raqolbi/go-scoreboard/internal/api"
	"github.com/raqolbi/go-scoreboard/internal/score"
	"github.com/raqolbi/go-scoreboard/internal/store"
)

func main() {
	st := store.NewMemory()

	// A few scores to look at. In part 14 the API gets a way to send them.
	for _, s := range []score.Score{
		{Player: "Rama", Board: score.Easy, Moves: 12, Seconds: 75},
		{Player: "Sinta", Board: score.Easy, Moves: 10, Seconds: 90},
		{Player: "Budi", Board: score.Hard, Moves: 24, Seconds: 200},
	} {
		if _, err := st.Add(s); err != nil {
			log.Fatal(err)
		}
	}

	app := api.New(st)
	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", app.Handler()))
}
