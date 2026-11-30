package main

import (
	"log"

	"github.com/aymenhta/dice/cmd/server/dice_server"
)

func main() {
	opts := parseRunOptions()

	srv := dice_server.NewDiceServer(opts.addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
