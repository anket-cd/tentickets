package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"tentickets-backend/middleware"
	"tentickets-backend/models"
	"tentickets-backend/repository"
	"tentickets-backend/utils"
)

type AuthHandler struct {
	repo      *repository.Repository
	jwtSecret string
}

func NewAuthHandler(repo *repository.Repository, jwtSecret string) *AuthHandler {
	return &AuthHandler{repo: repo, jwtSecret: jwtSecret}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Username == "" || req.Password == "" {
		utils.WriteError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	user, hash, err := h.repo.GetUserByUsername(req.Username)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch user")
		return
	}
	if user == nil || !utils.CheckPassword(hash, req.Password) {
		utils.WriteError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if user.Status != models.StatusActive {
		utils.WriteError(w, http.StatusForbidden, "account is deactivated")
		return
	}

	token, err := utils.CreateToken(user.ID, user.Username, user.Role, user.FullName, h.jwtSecret)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to create token")
		return
	}

	dashboard := "/cashier"
	if user.Role == models.RoleAdmin {
		dashboard = "/admin"
	}

	utils.WriteJSON(w, http.StatusOK, models.LoginResponse{
		Token:     token,
		User:      *user,
		Dashboard: dashboard,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "logged out successfully",
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.GetAuthUser(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.repo.GetUserByID(authUser.ID)
	if err != nil || user == nil {
		utils.WriteError(w, http.StatusNotFound, "user not found")
		return
	}
	user.Password = ""

	utils.WriteJSON(w, http.StatusOK, user)
}

type TicketHandler struct {
	repo *repository.Repository
}

func NewTicketHandler(repo *repository.Repository) *TicketHandler {
	return &TicketHandler{repo: repo}
}

func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.GetAuthUser(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.CustomerName == "" {
		utils.WriteError(w, http.StatusBadRequest, "customer_name is required")
		return
	}
	if !utils.ValidateMobile(req.MobileNumber) {
		utils.WriteError(w, http.StatusBadRequest, "invalid mobile number (10 digits starting with 6-9)")
		return
	}
	if req.VisitDate == "" {
		utils.WriteError(w, http.StatusBadRequest, "visit_date is required")
		return
	}
	visitDate, err := utils.ParseDate(req.VisitDate)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	ticketType, ok := utils.NormalizeTicketType(req.TicketType)
	if !ok {
		utils.WriteError(w, http.StatusBadRequest, "ticket_type must be full_park or activities_10")
		return
	}

	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	paymentMethod, ok := utils.NormalizePaymentMethod(req.PaymentMethod)
	if !ok {
		utils.WriteError(w, http.StatusBadRequest, "payment_method must be cash, upi, or card")
		return
	}

	unitPrice, _ := models.UnitPriceForType(ticketType)
	bandColor := models.BandColorForType(ticketType)

	user, _ := h.repo.GetUserByID(authUser.ID)

	ticket := &models.Ticket{
		CustomerName:  req.CustomerName,
		MobileNumber:  req.MobileNumber,
		Address:       req.Address,
		VisitDate:     utils.FormatDateISO(visitDate),
		TicketType:    ticketType,
		Quantity:      req.Quantity,
		UnitPrice:     unitPrice,
		TotalAmount:   utils.Round2(unitPrice * float64(req.Quantity)),
		PaymentMethod: paymentMethod,
		BandColor:     bandColor,
		CashierID:     authUser.ID,
	}

	if user != nil && user.CounterID != nil {
		ticket.CounterID = user.CounterID
	}

	if err := h.repo.CreateTicket(ticket); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	ticket.TicketTypeLabel = models.TicketTypeLabel(ticket.TicketType)
	ticket.IssueBand = ticket.BandColor != models.BandColorNone
	ticket.BandMessage = models.BandMessageForColor(ticket.BandColor)
	ticket.CashierName = authUser.FullName

	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"message": "Ticket Generated Successfully. " + ticket.BandMessage,
		"ticket":  ticket,
	})
}

func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}

	tickets, err := h.repo.ListRecentTickets(limit)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch tickets")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"tickets": tickets,
		"count":   len(tickets),
	})
}

type DashboardHandler struct {
	repo *repository.Repository
}

func NewDashboardHandler(repo *repository.Repository) *DashboardHandler {
	return &DashboardHandler{repo: repo}
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.repo.GetDashboardSummary()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch dashboard summary")
		return
	}
	utils.WriteJSON(w, http.StatusOK, summary)
}

func (h *DashboardHandler) RevenueDistribution(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetRevenueDistribution()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch revenue distribution")
		return
	}
	utils.WriteJSON(w, http.StatusOK, data)
}

func (h *DashboardHandler) WeeklyRevenue(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetWeeklyRevenue()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch weekly revenue")
		return
	}
	utils.WriteJSON(w, http.StatusOK, data)
}

func (h *DashboardHandler) MonthlySales(w http.ResponseWriter, r *http.Request) {
	year := timeNowYear(r)
	data, err := h.repo.GetMonthlySales(year)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch monthly sales")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"year":   year,
		"months": data,
	})
}

func (h *DashboardHandler) YearlyRevenue(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetYearlyRevenue()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch yearly revenue")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"years": data,
	})
}

func (h *DashboardHandler) CounterRevenue(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetCounterRevenue()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch counter revenue")
		return
	}

	total := 0.0
	for _, c := range data {
		total += c.Revenue
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"total_revenue": utils.Round2(total),
		"counters":      data,
	})
}

func timeNowYear(r *http.Request) int {
	if y := r.URL.Query().Get("year"); y != "" {
		if year, err := strconv.Atoi(y); err == nil {
			return year
		}
	}
	return 0
}

type ReportHandler struct {
	repo *repository.Repository
}

func NewReportHandler(repo *repository.Repository) *ReportHandler {
	return &ReportHandler{repo: repo}
}

func (h *ReportHandler) Bands(w http.ResponseWriter, r *http.Request) {
	report, err := h.repo.GetBandReports()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch band reports")
		return
	}
	utils.WriteJSON(w, http.StatusOK, report)
}

func (h *ReportHandler) Cashiers(w http.ResponseWriter, r *http.Request) {
	reports, err := h.repo.GetCashierReports()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch cashier reports")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"cashiers": reports,
	})
}

type CustomerHandler struct {
	repo *repository.Repository
}

func NewCustomerHandler(repo *repository.Repository) *CustomerHandler {
	return &CustomerHandler{repo: repo}
}

func (h *CustomerHandler) List(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	customers, err := h.repo.ListCustomers(search)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch customers")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"customers": customers,
		"count":     len(customers),
	})
}

func (h *CustomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Name == "" {
		utils.WriteError(w, http.StatusBadRequest, "name is required")
		return
	}
	if !utils.ValidateMobile(req.MobileNumber) {
		utils.WriteError(w, http.StatusBadRequest, "invalid mobile number")
		return
	}

	var dob *time.Time
	if req.DOB != "" {
		parsed, err := utils.ParseDate(req.DOB)
		if err != nil {
			utils.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		dob = &parsed
	}

	customer, err := h.repo.CreateCustomer(req, dob)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to create customer")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, customer)
}

type UserHandler struct {
	repo *repository.Repository
}

func NewUserHandler(repo *repository.Repository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	role := r.URL.Query().Get("role")

	users, err := h.repo.ListUsers(search, role)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to fetch users")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"users": users,
		"count": len(users),
	})
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.repo.GetUserByID(id)
	if err != nil || user == nil {
		utils.WriteError(w, http.StatusNotFound, "user not found")
		return
	}

	utils.WriteJSON(w, http.StatusOK, user)
}

func (h *UserHandler) CreateCashier(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.GetAuthUser(r)
	if !ok || authUser.Role != models.RoleAdmin {
		utils.WriteError(w, http.StatusForbidden, "only admin can add cashiers")
		return
	}

	var req models.CreateCashierRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.FullName == "" || req.Username == "" || req.Email == "" {
		utils.WriteError(w, http.StatusBadRequest, "full_name, username, and email are required")
		return
	}

	plainPassword := utils.GeneratePassword(req.Username)
	hash, err := utils.HashPassword(plainPassword)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user := &models.User{
		FullName:  req.FullName,
		Username:  req.Username,
		Email:     req.Email,
		Role:      models.RoleCashier,
		Status:    models.StatusActive,
		CounterID: req.CounterID,
	}

	if err := h.repo.CreateUser(user, hash, plainPassword); err != nil {
		utils.WriteError(w, http.StatusConflict, "username or email already exists")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"message": "cashier created successfully",
		"user":    user,
	})
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	h.CreateCashier(w, r)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Role != nil {
		if role, ok := utils.NormalizeRole(*req.Role); ok {
			*req.Role = role
		} else {
			utils.WriteError(w, http.StatusBadRequest, "invalid role")
			return
		}
	}

	if err := h.repo.UpdateUser(id, req); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to update user")
		return
	}

	user, _ := h.repo.GetUserByID(id)
	utils.WriteJSON(w, http.StatusOK, user)
}

func (h *UserHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req models.UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	status, ok := utils.NormalizeStatus(req.Status)
	if !ok {
		utils.WriteError(w, http.StatusBadRequest, "status must be active or deactivated")
		return
	}

	if err := h.repo.UpdateUserStatus(id, status); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to update status")
		return
	}

	user, _ := h.repo.GetUserByID(id)
	utils.WriteJSON(w, http.StatusOK, user)
}

func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.repo.GetUserByID(id)
	if err != nil || user == nil {
		utils.WriteError(w, http.StatusNotFound, "user not found")
		return
	}

	plainPassword := utils.GeneratePassword(user.Username)
	hash, err := utils.HashPassword(plainPassword)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	if err := h.repo.ResetUserPassword(id, hash, plainPassword); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to reset password")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"message":  "password reset successfully",
		"password": plainPassword,
	})
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	if err := h.repo.DeleteUser(id); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "user deleted successfully",
	})
}

func pathID(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["id"])
}

// HealthHandler returns API health status.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "TenTicket API",
	})
}
