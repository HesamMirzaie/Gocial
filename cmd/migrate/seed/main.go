package main

import (
	"log"

	"github.com/HesamMirzaie/Gocial/internal/db"
	"github.com/HesamMirzaie/Gocial/internal/env"
	"github.com/HesamMirzaie/Gocial/internal/store"
)

func main() {
	addr := env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5433/socialnetwork?sslmode=disable")
	conn, err := db.New(addr, 3, "15m")
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	store := store.NewStorage(conn)

	if err := db.Seed(store, conn); err != nil {
		log.Fatal(err)
	}
}
