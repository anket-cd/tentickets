package seed

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"tentickets-backend/config"
	"tentickets-backend/models"
	"tentickets-backend/utils"
)

func Run(db *sql.DB, cfg config.SeedConfig) error {
	if !cfg.OnStartup {
		return nil
	}

	if err := ensureAdminUser(db, cfg); err != nil {
		return err
	}

	if cfg.SampleData {
		return insertSampleData(db)
	}
	return nil
}

func ensureAdminUser(db *sql.DB, cfg config.SeedConfig) error {
	if err := cfg.ValidateForBootstrap(); err != nil {
		return err
	}

	hash, err := utils.HashPassword(cfg.AdminPassword)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	var id int
	err = db.QueryRow(`SELECT id FROM users WHERE username = ?`, cfg.AdminUsername).Scan(&id)
	if err == sql.ErrNoRows {
		_, err = db.Exec(`
			INSERT INTO users (full_name, username, email, password_hash, plain_password, role, status)
			VALUES (?, ?, ?, ?, NULL, ?, 'active')`,
			cfg.AdminName, cfg.AdminUsername, cfg.AdminEmail, hash, models.RoleAdmin)
		if err != nil {
			return fmt.Errorf("create admin: %w", err)
		}
		log.Printf("seed: created admin %q", cfg.AdminUsername)
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup admin: %w", err)
	}

	_, err = db.Exec(`
		UPDATE users SET full_name = ?, email = ?, password_hash = ?, role = ?, status = 'active'
		WHERE id = ?`,
		cfg.AdminName, cfg.AdminEmail, hash, models.RoleAdmin, id)
	if err != nil {
		return fmt.Errorf("update admin: %w", err)
	}
	log.Printf("seed: admin %q password synced from .env", cfg.AdminUsername)
	return nil
}

func insertSampleData(db *sql.DB) error {
	var ticketCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM tickets").Scan(&ticketCount); err != nil {
		return err
	}
	if ticketCount > 0 {
		return nil
	}

	var cashierID int
	err := db.QueryRow(`SELECT id FROM users WHERE role = 'cashier' ORDER BY id LIMIT 1`).Scan(&cashierID)
	if err == sql.ErrNoRows {
		err = db.QueryRow(`SELECT id FROM users WHERE role = 'admin' ORDER BY id LIMIT 1`).Scan(&cashierID)
	}
	if err != nil {
		return nil
	}

	samples := []struct {
		name, mobile, ticketType, payment string
		qty, counter, daysAgo             int
	}{
		{"Rohit Sharma", "9876543210", models.TicketTypeFullPark, models.PaymentCash, 2, 1, 0},
		{"Priya Singh", "9123456780", models.TicketTypeActivities10, models.PaymentUPI, 1, 2, 0},
	}

	for _, s := range samples {
		unit, _ := models.UnitPriceForType(s.ticketType)
		total := unit * float64(s.qty)
		band := models.BandColorForType(s.ticketType)
		createdAt := time.Now().AddDate(0, 0, -s.daysAgo)
		_, _ = db.Exec(`
			INSERT INTO tickets (customer_name, mobile_number, visit_date, ticket_type, quantity,
				unit_price, total_amount, payment_method, band_color, cashier_id, counter_id, created_at)
			VALUES (?, ?, CURDATE(), ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s.name, s.mobile, s.ticketType, s.qty, unit, total, s.payment, band, cashierID, s.counter, createdAt)
	}
	log.Printf("seed: sample tickets inserted")
	return nil
}
