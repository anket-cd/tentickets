package main

import (
	"fmt"
	"log"
	"os"

	"tentickets-backend/config"
	"tentickets-backend/database"
	"tentickets-backend/seed"
)
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Connect(cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := seed.Run(db, cfg.Seed); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Admin password reset OK.")
	fmt.Printf("  Username: %s\n", cfg.Seed.AdminUsername)
	fmt.Printf("  Password: (value of ADMIN_PASSWORD in backend/.env)\n")
	os.Exit(0)
}
