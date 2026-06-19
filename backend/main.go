package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"tentickets-backend/config"
	"tentickets-backend/database"
	"tentickets-backend/handlers"
	"tentickets-backend/middleware"
	"tentickets-backend/repository"
	"tentickets-backend/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.DSN())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	if err := seed.Run(db, cfg.Seed); err != nil {
		log.Fatalf("seed: %v", err)
	}

	repo := repository.New(db)
	authHandler := handlers.NewAuthHandler(repo, cfg.JWTSecret)
	ticketHandler := handlers.NewTicketHandler(repo)
	dashboardHandler := handlers.NewDashboardHandler(repo)
	reportHandler := handlers.NewReportHandler(repo)
	customerHandler := handlers.NewCustomerHandler(repo)
	userHandler := handlers.NewUserHandler(repo)

	r := mux.NewRouter()

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/health", handlers.HealthHandler).Methods(http.MethodGet)
	api.HandleFunc("/auth/login", authHandler.Login).Methods(http.MethodPost)

	protected := api.PathPrefix("").Subrouter()
	protected.Use(middleware.Auth(cfg.JWTSecret))
	protected.HandleFunc("/auth/logout", authHandler.Logout).Methods(http.MethodPost)
	protected.HandleFunc("/auth/me", authHandler.Me).Methods(http.MethodGet)

	cashier := protected.PathPrefix("").Subrouter()
	cashier.Use(middleware.RequireCashier)
	cashier.HandleFunc("/tickets", ticketHandler.Create).Methods(http.MethodPost)
	cashier.HandleFunc("/tickets", ticketHandler.List).Methods(http.MethodGet)

	admin := protected.PathPrefix("").Subrouter()
	admin.Use(middleware.RequireAdmin)
	admin.HandleFunc("/dashboard/summary", dashboardHandler.Summary).Methods(http.MethodGet)
	admin.HandleFunc("/dashboard/revenue/distribution", dashboardHandler.RevenueDistribution).Methods(http.MethodGet)
	admin.HandleFunc("/dashboard/revenue/weekly", dashboardHandler.WeeklyRevenue).Methods(http.MethodGet)
	admin.HandleFunc("/dashboard/monthly-sales", dashboardHandler.MonthlySales).Methods(http.MethodGet)
	admin.HandleFunc("/dashboard/yearly-revenue", dashboardHandler.YearlyRevenue).Methods(http.MethodGet)
	admin.HandleFunc("/dashboard/counter-revenue", dashboardHandler.CounterRevenue).Methods(http.MethodGet)
	admin.HandleFunc("/reports/bands", reportHandler.Bands).Methods(http.MethodGet)
	admin.HandleFunc("/reports/cashiers", reportHandler.Cashiers).Methods(http.MethodGet)
	admin.HandleFunc("/customers", customerHandler.List).Methods(http.MethodGet)
	admin.HandleFunc("/customers", customerHandler.Create).Methods(http.MethodPost)
	admin.HandleFunc("/cashiers", userHandler.CreateCashier).Methods(http.MethodPost)
	admin.HandleFunc("/users", userHandler.List).Methods(http.MethodGet)
	admin.HandleFunc("/users", userHandler.CreateCashier).Methods(http.MethodPost)
	admin.HandleFunc("/users/{id}", userHandler.Get).Methods(http.MethodGet)
	admin.HandleFunc("/users/{id}", userHandler.Update).Methods(http.MethodPut)
	admin.HandleFunc("/users/{id}", userHandler.Delete).Methods(http.MethodDelete)
	admin.HandleFunc("/users/{id}/status", userHandler.UpdateStatus).Methods(http.MethodPatch)
	admin.HandleFunc("/users/{id}/reset-password", userHandler.ResetPassword).Methods(http.MethodPost)

	addr := ":" + cfg.Port
	handler := middleware.CORS(cfg.CORSOrigin)(r)
	log.Printf("TenTicket API running on http://127.0.0.1%s (PORT=%s)", addr, cfg.Port)
	log.Printf("Frontend proxy should use BACKEND_URL=http://127.0.0.1:%s", cfg.Port)
	log.Fatal(http.ListenAndServe(addr, handler))
}
