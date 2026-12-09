package main

import (
	"Social/internal/db"
	"Social/internal/env"
	"Social/internal/store"
	"log"
)

func main() {
	addr := env.GetString("DB_MIGRATOR_ADDR", "postgres://admin:adminpassword@localhost/social?sslmode=disable")
	conn, err := db.New(addr, 3, 3, "15m")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	store := store.NewPostgresStorage(conn)
	db.Seed(store, conn)
}
