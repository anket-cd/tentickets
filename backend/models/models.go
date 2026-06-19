package models

import "time"

const (
	TicketTypeFullPark     = "full_park"
	TicketTypeActivities10 = "activities_10"

	TicketPriceFullPark     = 500.00
	TicketPriceActivities10 = 300.00

	BandColorRed  = "red"
	BandColorBlue = "blue"
	BandColorNone = "none"

	RoleAdmin   = "admin"
	RoleCashier = "cashier"

	StatusActive      = "active"
	StatusDeactivated = "deactivated"

	PaymentCash = "cash"
	PaymentUPI  = "upi"
	PaymentCard = "card"
)

type User struct {
	ID            int       `json:"id"`
	FullName      string    `json:"full_name"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	Password      string    `json:"password,omitempty"`
	CounterID     *int      `json:"counter_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Customer struct {
	ID           int        `json:"id"`
	Name         string     `json:"name"`
	MobileNumber string     `json:"mobile_number"`
	DOB          *time.Time `json:"dob,omitempty"`
	Address      string     `json:"address,omitempty"`
	VisitCount   int        `json:"visit_count"`
	CreatedAt    time.Time  `json:"created_at"`
}

type Ticket struct {
	ID             int       `json:"id"`
	CustomerID     *int      `json:"customer_id,omitempty"`
	CustomerName   string    `json:"customer_name"`
	MobileNumber   string    `json:"mobile_number"`
	Address        string    `json:"address,omitempty"`
	VisitDate      string    `json:"visit_date"`
	TicketType     string    `json:"ticket_type"`
	TicketTypeLabel string   `json:"ticket_type_label"`
	Quantity       int       `json:"quantity"`
	UnitPrice      float64   `json:"unit_price"`
	TotalAmount    float64   `json:"total_amount"`
	PaymentMethod  string    `json:"payment_method"`
	BandColor      string    `json:"band_color"`
	IssueBand      bool      `json:"issue_band"`
	BandMessage    string    `json:"band_message,omitempty"`
	CashierID      int       `json:"cashier_id"`
	CashierName    string    `json:"cashier_name,omitempty"`
	CounterID      *int      `json:"counter_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type TodaySalesSummary struct {
	TotalTicketsSold    int `json:"total_tickets_sold"`
	FullParkTickets     int `json:"full_park_tickets"`
	Activities10Tickets int `json:"activities_10_tickets"`
}

type BandReport struct {
	RedBandsIssued  int `json:"red_bands_issued"`
	BlueBandsIssued int `json:"blue_bands_issued"`
}

type DashboardSummary struct {
	TodaySales TodaySalesSummary `json:"today_sales"`
	BandReport BandReport        `json:"band_report"`
}

type PaymentBreakdown struct {
	Method     string  `json:"method"`
	Amount     float64 `json:"amount"`
	Percentage float64 `json:"percentage"`
}

type RevenueDistribution struct {
	TotalRevenue        float64            `json:"total_revenue"`
	GrowthPercentage    float64            `json:"growth_percentage"`
	GrowthLabel         string             `json:"growth_label"`
	PaymentBreakdown    []PaymentBreakdown `json:"payment_breakdown"`
	HighestSource       string             `json:"highest_source"`
	TotalTransactions   int                `json:"total_transactions"`
}

type DailyRevenue struct {
	Day     string  `json:"day"`
	Date    string  `json:"date"`
	Revenue float64 `json:"revenue"`
}

type WeeklyRevenue struct {
	GrowthPercentage float64        `json:"growth_percentage"`
	GrowthLabel      string         `json:"growth_label"`
	Days             []DailyRevenue `json:"days"`
}

type MonthlySales struct {
	Month   string  `json:"month"`
	MonthNum int    `json:"month_num"`
	Revenue float64 `json:"revenue"`
}

type YearlyRevenue struct {
	Year    int     `json:"year"`
	Revenue float64 `json:"revenue"`
}

type CounterRevenue struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Revenue     float64 `json:"revenue"`
	Percentage  float64 `json:"percentage"`
}

type CashierReport struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Collection float64 `json:"collection"`
	Tickets    int     `json:"tickets"`
}

type APIError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	User      User   `json:"user"`
	Dashboard string `json:"dashboard"`
}

type CreateTicketRequest struct {
	CustomerName  string `json:"customer_name"`
	MobileNumber  string `json:"mobile_number"`
	Address       string `json:"address"`
	VisitDate     string `json:"visit_date"`
	TicketType    string `json:"ticket_type"`
	Quantity      int    `json:"quantity"`
	PaymentMethod string `json:"payment_method"`
}

type CreateCashierRequest struct {
	FullName  string `json:"full_name"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	CounterID *int   `json:"counter_id,omitempty"`
}

type UpdateUserRequest struct {
	FullName  *string `json:"full_name,omitempty"`
	Username  *string `json:"username,omitempty"`
	Email     *string `json:"email,omitempty"`
	Role      *string `json:"role,omitempty"`
	CounterID *int    `json:"counter_id,omitempty"`
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

type CreateCustomerRequest struct {
	Name         string `json:"name"`
	MobileNumber string `json:"mobile_number"`
	DOB          string `json:"dob,omitempty"`
	Address      string `json:"address,omitempty"`
}

func TicketTypeLabel(ticketType string) string {
	switch ticketType {
	case TicketTypeFullPark:
		return "Full Park"
	case TicketTypeActivities10:
		return "10 Activities"
	default:
		return ticketType
	}
}

func UnitPriceForType(ticketType string) (float64, bool) {
	switch ticketType {
	case TicketTypeFullPark:
		return TicketPriceFullPark, true
	case TicketTypeActivities10:
		return TicketPriceActivities10, true
	default:
		return 0, false
	}
}

func BandColorForType(ticketType string) string {
	switch ticketType {
	case TicketTypeFullPark:
		return BandColorRed
	case TicketTypeActivities10:
		return BandColorBlue
	default:
		return BandColorNone
	}
}

func BandMessageForColor(color string) string {
	switch color {
	case BandColorRed:
		return "Issue RED Band"
	case BandColorBlue:
		return "Issue BLUE Band"
	default:
		return ""
	}
}
