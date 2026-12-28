package main

import (
	"context"
	"log"

	"wf_server_v2/internal/bootstrap"
)

func main() {
	if err := bootstrap.Migrate(context.Background()); err != nil {
		log.Fatal(err)
	}
}
