package utils

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tentickets-backend/models"
)

var mobileRegex = regexp.MustCompile(`^[6-9]\d{9}$`)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func GeneratePassword(prefix string) string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 5)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		b[i] = chars[n.Int64()]
	}
	p := strings.ToUpper(prefix)
	if len(p) > 3 {
		p = p[:3]
	}
	return p + string(b)
}

func ParseDate(input string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"02-01-2006",
		"02/01/2006",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, input); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date format, use YYYY-MM-DD or DD-MM-YYYY")
}

func FormatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02-01-2006")
}

func FormatDateISO(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func ValidateMobile(mobile string) bool {
	mobile = strings.TrimSpace(mobile)
	return mobileRegex.MatchString(mobile)
}

func NormalizePaymentMethod(method string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "cash":
		return models.PaymentCash, true
	case "upi":
		return models.PaymentUPI, true
	case "card":
		return models.PaymentCard, true
	default:
		return "", false
	}
}

func NormalizeRole(role string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case models.RoleAdmin:
		return models.RoleAdmin, true
	case models.RoleCashier:
		return models.RoleCashier, true
	default:
		return "", false
	}
}

func NormalizeStatus(status string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case models.StatusActive:
		return models.StatusActive, true
	case models.StatusDeactivated:
		return models.StatusDeactivated, true
	default:
		return "", false
	}
}

func NormalizeTicketType(ticketType string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(ticketType)) {
	case models.TicketTypeFullPark, "full park":
		return models.TicketTypeFullPark, true
	case models.TicketTypeActivities10, "10 activities", "activities":
		return models.TicketTypeActivities10, true
	default:
		return "", false
	}
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, models.APIError{Error: http.StatusText(status), Message: message})
}

func PaymentMethodLabel(method string) string {
	switch method {
	case models.PaymentCash:
		return "Cash"
	case models.PaymentUPI:
		return "UPI"
	case models.PaymentCard:
		return "Card"
	default:
		return method
	}
}

func Round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

func Percentage(part, total float64) float64 {
	if total == 0 {
		return 0
	}
	return Round2((part / total) * 100)
}
