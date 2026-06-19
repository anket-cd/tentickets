package repository

import (
	"database/sql"
	"strings"
	"time"

	"tentickets-backend/models"
	"tentickets-backend/utils"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserByUsername(username string) (*models.User, string, error) {
	row := r.db.QueryRow(`
		SELECT id, full_name, username, email, password_hash, role, status, counter_id, created_at, updated_at
		FROM users WHERE username = ? LIMIT 1`, username)

	var u models.User
	var counterID sql.NullInt64
	var hash string
	err := row.Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &hash, &u.Role, &u.Status, &counterID, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	if counterID.Valid {
		v := int(counterID.Int64)
		u.CounterID = &v
	}
	return &u, hash, nil
}

func (r *Repository) GetUserByID(id int) (*models.User, error) {
	row := r.db.QueryRow(`
		SELECT id, full_name, username, email, plain_password, role, status, counter_id, created_at, updated_at
		FROM users WHERE id = ? LIMIT 1`, id)

	var u models.User
	var counterID sql.NullInt64
	var plainPassword sql.NullString
	err := row.Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &plainPassword, &u.Role, &u.Status, &counterID, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if counterID.Valid {
		v := int(counterID.Int64)
		u.CounterID = &v
	}
	if plainPassword.Valid {
		u.Password = plainPassword.String
	}
	return &u, nil
}

func (r *Repository) ListUsers(search, role string) ([]models.User, error) {
	query := `
		SELECT id, full_name, username, email, plain_password, role, status, counter_id, created_at, updated_at
		FROM users WHERE 1=1`
	args := []any{}

	if role != "" && role != "all" {
		query += " AND role = ?"
		args = append(args, role)
	}
	if search != "" {
		query += " AND (full_name LIKE ? OR username LIKE ? OR email LIKE ?)"
		like := "%" + search + "%"
		args = append(args, like, like, like)
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		var counterID sql.NullInt64
		var plainPassword sql.NullString
		if err := rows.Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &plainPassword, &u.Role, &u.Status, &counterID, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		if counterID.Valid {
			v := int(counterID.Int64)
			u.CounterID = &v
		}
		if plainPassword.Valid {
			u.Password = plainPassword.String
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repository) CreateUser(u *models.User, passwordHash, plainPassword string) error {
	res, err := r.db.Exec(`
		INSERT INTO users (full_name, username, email, password_hash, plain_password, role, status, counter_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.FullName, u.Username, u.Email, passwordHash, plainPassword, u.Role, u.Status, u.CounterID)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = int(id)
	u.Password = plainPassword
	return nil
}

func (r *Repository) UpdateUser(id int, req models.UpdateUserRequest) error {
	sets := []string{}
	args := []any{}

	if req.FullName != nil {
		sets = append(sets, "full_name = ?")
		args = append(args, *req.FullName)
	}
	if req.Username != nil {
		sets = append(sets, "username = ?")
		args = append(args, *req.Username)
	}
	if req.Email != nil {
		sets = append(sets, "email = ?")
		args = append(args, *req.Email)
	}
	if req.Role != nil {
		sets = append(sets, "role = ?")
		args = append(args, *req.Role)
	}
	if req.CounterID != nil {
		sets = append(sets, "counter_id = ?")
		args = append(args, *req.CounterID)
	}

	if len(sets) == 0 {
		return nil
	}

	query := "UPDATE users SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	args = append(args, id)
	_, err := r.db.Exec(query, args...)
	return err
}

func (r *Repository) UpdateUserStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE users SET status = ? WHERE id = ?", status, id)
	return err
}

func (r *Repository) ResetUserPassword(id int, passwordHash, plainPassword string) error {
	_, err := r.db.Exec("UPDATE users SET password_hash = ?, plain_password = ? WHERE id = ?", passwordHash, plainPassword, id)
	return err
}

func (r *Repository) DeleteUser(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *Repository) UpsertCustomer(name, mobile, address string, dob *time.Time) (int, error) {
	var id int
	err := r.db.QueryRow("SELECT id FROM customers WHERE mobile_number = ?", mobile).Scan(&id)
	if err == nil {
		_, err = r.db.Exec(`
			UPDATE customers SET name = ?, address = COALESCE(?, address), dob = COALESCE(?, dob)
			WHERE id = ?`, name, nullString(address), dob, id)
		return id, err
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	res, err := r.db.Exec(`
		INSERT INTO customers (name, mobile_number, address, dob)
		VALUES (?, ?, ?, ?)`, name, mobile, nullString(address), dob)
	if err != nil {
		return 0, err
	}
	newID, err := res.LastInsertId()
	return int(newID), err
}

func (r *Repository) CreateCustomer(req models.CreateCustomerRequest, dob *time.Time) (*models.Customer, error) {
	res, err := r.db.Exec(`
		INSERT INTO customers (name, mobile_number, dob, address)
		VALUES (?, ?, ?, ?)`, req.Name, req.MobileNumber, dob, nullString(req.Address))
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return r.GetCustomerByID(int(id))
}

func (r *Repository) GetCustomerByID(id int) (*models.Customer, error) {
	row := r.db.QueryRow(`
		SELECT c.id, c.name, c.mobile_number, c.dob, c.address, c.created_at,
			(SELECT COUNT(*) FROM tickets t WHERE t.mobile_number = c.mobile_number) AS visit_count
		FROM customers c WHERE c.id = ?`, id)

	var c models.Customer
	var dob sql.NullTime
	var address sql.NullString
	err := row.Scan(&c.ID, &c.Name, &c.MobileNumber, &dob, &address, &c.CreatedAt, &c.VisitCount)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if dob.Valid {
		t := dob.Time
		c.DOB = &t
	}
	if address.Valid {
		c.Address = address.String
	}
	return &c, nil
}

func (r *Repository) ListCustomers(search string) ([]models.Customer, error) {
	query := `
		SELECT c.id, c.name, c.mobile_number, c.dob, c.address, c.created_at,
			(SELECT COUNT(*) FROM tickets t WHERE t.mobile_number = c.mobile_number) AS visit_count
		FROM customers c WHERE 1=1`
	args := []any{}
	if search != "" {
		query += " AND (c.name LIKE ? OR c.mobile_number LIKE ?)"
		like := "%" + search + "%"
		args = append(args, like, like)
	}
	query += " ORDER BY c.created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var c models.Customer
		var dob sql.NullTime
		var address sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &c.MobileNumber, &dob, &address, &c.CreatedAt, &c.VisitCount); err != nil {
			return nil, err
		}
		if dob.Valid {
			t := dob.Time
			c.DOB = &t
		}
		if address.Valid {
			c.Address = address.String
		}
		customers = append(customers, c)
	}
	return customers, rows.Err()
}

func (r *Repository) CreateTicket(t *models.Ticket) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	customerID, err := r.upsertCustomerTx(tx, t.CustomerName, t.MobileNumber, t.Address, nil)
	if err != nil {
		return err
	}

	res, err := tx.Exec(`
		INSERT INTO tickets (
			customer_id, customer_name, mobile_number, address, visit_date,
			ticket_type, quantity, unit_price, total_amount, payment_method,
			band_color, cashier_id, counter_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		customerID, t.CustomerName, t.MobileNumber, nullString(t.Address), t.VisitDate,
		t.TicketType, t.Quantity, t.UnitPrice, t.TotalAmount, t.PaymentMethod,
		t.BandColor, t.CashierID, t.CounterID)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	t.ID = int(id)
	t.CustomerID = &customerID

	return tx.Commit()
}

func (r *Repository) upsertCustomerTx(tx *sql.Tx, name, mobile, address string, dob *time.Time) (int, error) {
	var id int
	err := tx.QueryRow("SELECT id FROM customers WHERE mobile_number = ?", mobile).Scan(&id)
	if err == nil {
		_, err = tx.Exec(`
			UPDATE customers SET name = ?, address = COALESCE(?, address)
			WHERE id = ?`, name, nullString(address), id)
		return id, err
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := tx.Exec(`
		INSERT INTO customers (name, mobile_number, address, dob)
		VALUES (?, ?, ?, ?)`, name, mobile, nullString(address), dob)
	if err != nil {
		return 0, err
	}
	newID, _ := res.LastInsertId()
	return int(newID), nil
}

func (r *Repository) ListRecentTickets(limit int) ([]models.Ticket, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.Query(`
		SELECT t.id, t.customer_id, t.customer_name, t.mobile_number, t.address, t.visit_date,
			t.ticket_type, t.quantity, t.unit_price, t.total_amount, t.payment_method,
			t.band_color, t.cashier_id, u.full_name, t.counter_id, t.created_at
		FROM tickets t
		LEFT JOIN users u ON u.id = t.cashier_id
		ORDER BY t.created_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTickets(rows)
}

func (r *Repository) GetDashboardSummary() (*models.DashboardSummary, error) {
	var summary models.DashboardSummary

	err := r.db.QueryRow(`
		SELECT
			COALESCE(SUM(quantity), 0),
			COALESCE(SUM(CASE WHEN ticket_type = 'full_park' THEN quantity ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN ticket_type = 'activities_10' THEN quantity ELSE 0 END), 0)
		FROM tickets WHERE DATE(created_at) = CURDATE()`).
		Scan(&summary.TodaySales.TotalTicketsSold, &summary.TodaySales.FullParkTickets, &summary.TodaySales.Activities10Tickets)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN band_color = 'red' THEN quantity ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN band_color = 'blue' THEN quantity ELSE 0 END), 0)
		FROM tickets WHERE DATE(created_at) = CURDATE()`).
		Scan(&summary.BandReport.RedBandsIssued, &summary.BandReport.BlueBandsIssued)
	if err != nil {
		return nil, err
	}

	return &summary, nil
}

func (r *Repository) GetBandReports() (*models.BandReport, error) {
	var report models.BandReport
	err := r.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN band_color = 'red' THEN quantity ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN band_color = 'blue' THEN quantity ELSE 0 END), 0)
		FROM tickets WHERE DATE(created_at) = CURDATE()`).
		Scan(&report.RedBandsIssued, &report.BlueBandsIssued)
	return &report, err
}

func (r *Repository) GetRevenueDistribution() (*models.RevenueDistribution, error) {
	rows, err := r.db.Query(`
		SELECT payment_method, COALESCE(SUM(total_amount), 0), COUNT(*)
		FROM tickets
		WHERE created_at >= DATE_SUB(CURDATE(), INTERVAL 7 DAY)
		GROUP BY payment_method`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := &models.RevenueDistribution{
		GrowthLabel: "This Week",
	}

	methodTotals := map[string]float64{}
	methodCounts := map[string]int{}

	for rows.Next() {
		var method string
		var amount float64
		var count int
		if err := rows.Scan(&method, &amount, &count); err != nil {
			return nil, err
		}
		methodTotals[method] = amount
		methodCounts[method] = count
		result.TotalRevenue += amount
		result.TotalTransactions += count
	}

	prevTotal, _ := r.sumRevenueBetween(time.Now().AddDate(0, 0, -14), time.Now().AddDate(0, 0, -7))
	if prevTotal > 0 {
		result.GrowthPercentage = utils.Round2(((result.TotalRevenue - prevTotal) / prevTotal) * 100)
	}

	order := []string{models.PaymentCash, models.PaymentUPI, models.PaymentCard}
	highestAmount := 0.0
	for _, method := range order {
		amount := methodTotals[method]
		breakdown := models.PaymentBreakdown{
			Method:     utils.PaymentMethodLabel(method),
			Amount:     utils.Round2(amount),
			Percentage: utils.Percentage(amount, result.TotalRevenue),
		}
		result.PaymentBreakdown = append(result.PaymentBreakdown, breakdown)
		if amount > highestAmount {
			highestAmount = amount
			result.HighestSource = utils.PaymentMethodLabel(method)
		}
	}

	result.TotalRevenue = utils.Round2(result.TotalRevenue)
	return result, nil
}

func (r *Repository) GetWeeklyRevenue() (*models.WeeklyRevenue, error) {
	rows, err := r.db.Query(`
		SELECT DATE(created_at) AS d, COALESCE(SUM(total_amount), 0)
		FROM tickets
		WHERE created_at >= DATE_SUB(CURDATE(), INTERVAL 6 DAY)
		GROUP BY DATE(created_at)
		ORDER BY d`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dayMap := map[string]float64{}
	for rows.Next() {
		var d time.Time
		var amount float64
		if err := rows.Scan(&d, &amount); err != nil {
			return nil, err
		}
		dayMap[d.Format("2006-01-02")] = amount
	}

	result := &models.WeeklyRevenue{GrowthLabel: "This Week"}
	total := 0.0
	for i := 6; i >= 0; i-- {
		day := time.Now().AddDate(0, 0, -i)
		key := day.Format("2006-01-02")
		amount := utils.Round2(dayMap[key])
		total += amount
		result.Days = append(result.Days, models.DailyRevenue{
			Day:     day.Format("Mon"),
			Date:    key,
			Revenue: amount,
		})
	}

	prevTotal, _ := r.sumRevenueBetween(time.Now().AddDate(0, 0, -13), time.Now().AddDate(0, 0, -7))
	if prevTotal > 0 {
		result.GrowthPercentage = utils.Round2(((total - prevTotal) / prevTotal) * 100)
	}

	return result, nil
}

func (r *Repository) GetMonthlySales(year int) ([]models.MonthlySales, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	rows, err := r.db.Query(`
		SELECT MONTH(created_at) AS m, COALESCE(SUM(total_amount), 0)
		FROM tickets
		WHERE YEAR(created_at) = ?
		GROUP BY MONTH(created_at)
		ORDER BY m`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	monthMap := map[int]float64{}
	for rows.Next() {
		var month int
		var amount float64
		if err := rows.Scan(&month, &amount); err != nil {
			return nil, err
		}
		monthMap[month] = amount
	}

	monthNames := []string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	var sales []models.MonthlySales
	for m := 1; m <= 12; m++ {
		sales = append(sales, models.MonthlySales{
			Month:    monthNames[m],
			MonthNum: m,
			Revenue:  utils.Round2(monthMap[m]),
		})
	}
	return sales, nil
}

func (r *Repository) GetYearlyRevenue() ([]models.YearlyRevenue, error) {
	rows, err := r.db.Query(`
		SELECT YEAR(created_at) AS y, COALESCE(SUM(total_amount), 0)
		FROM tickets
		GROUP BY YEAR(created_at)
		ORDER BY y`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []models.YearlyRevenue
	for rows.Next() {
		var item models.YearlyRevenue
		if err := rows.Scan(&item.Year, &item.Revenue); err != nil {
			return nil, err
		}
		item.Revenue = utils.Round2(item.Revenue)
		data = append(data, item)
	}
	return data, nil
}

func (r *Repository) GetCounterRevenue() ([]models.CounterRevenue, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.name, c.description, COALESCE(SUM(t.total_amount), 0)
		FROM counters c
		LEFT JOIN tickets t ON t.counter_id = c.id
		GROUP BY c.id, c.name, c.description
		ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counters []models.CounterRevenue
	total := 0.0
	for rows.Next() {
		var c models.CounterRevenue
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Revenue); err != nil {
			return nil, err
		}
		c.Revenue = utils.Round2(c.Revenue)
		total += c.Revenue
		counters = append(counters, c)
	}
	for i := range counters {
		counters[i].Percentage = utils.Percentage(counters[i].Revenue, total)
	}
	return counters, nil
}

func (r *Repository) GetCashierReports() ([]models.CashierReport, error) {
	rows, err := r.db.Query(`
		SELECT u.id, u.full_name,
			COALESCE(SUM(t.total_amount), 0),
			COALESCE(SUM(t.quantity), 0)
		FROM users u
		LEFT JOIN tickets t ON t.cashier_id = u.id AND DATE(t.created_at) = CURDATE()
		WHERE u.role = 'cashier'
		GROUP BY u.id, u.full_name
		ORDER BY COALESCE(SUM(t.total_amount), 0) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []models.CashierReport
	for rows.Next() {
		var item models.CashierReport
		if err := rows.Scan(&item.ID, &item.Name, &item.Collection, &item.Tickets); err != nil {
			return nil, err
		}
		item.Collection = utils.Round2(item.Collection)
		reports = append(reports, item)
	}
	return reports, nil
}

func (r *Repository) sumRevenueBetween(start, end time.Time) (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow(`
		SELECT COALESCE(SUM(total_amount), 0)
		FROM tickets
		WHERE created_at >= ? AND created_at < ?`, start, end).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total.Float64, nil
}

func scanTickets(rows *sql.Rows) ([]models.Ticket, error) {
	var tickets []models.Ticket
	for rows.Next() {
		var t models.Ticket
		var customerID, counterID sql.NullInt64
		var address sql.NullString
		var visitDate time.Time
		if err := rows.Scan(
			&t.ID, &customerID, &t.CustomerName, &t.MobileNumber, &address, &visitDate,
			&t.TicketType, &t.Quantity, &t.UnitPrice, &t.TotalAmount, &t.PaymentMethod,
			&t.BandColor, &t.CashierID, &t.CashierName, &counterID, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		if customerID.Valid {
			v := int(customerID.Int64)
			t.CustomerID = &v
		}
		if counterID.Valid {
			v := int(counterID.Int64)
			t.CounterID = &v
		}
		if address.Valid {
			t.Address = address.String
		}
		t.VisitDate = utils.FormatDateISO(visitDate)
		t.TicketTypeLabel = models.TicketTypeLabel(t.TicketType)
		t.IssueBand = t.BandColor != models.BandColorNone
		t.BandMessage = models.BandMessageForColor(t.BandColor)
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}

func nullString(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
