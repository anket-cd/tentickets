# TenTicket Backend (Go + MySQL + gorilla/mux)

REST API backend for the TenTicket Smart Ticket Management dashboard.

## Setup

### 1. Create MySQL database

```bash
mysql -u root -p < migrations/schema.sql
```

### 2. Configure environment

```bash
cp .env.example .env
# Edit .env with your MySQL credentials
```

### 3. Run the server

```bash
go run main.go
# or
./tenticket-api
```

Server starts at **http://localhost:8080**

## Default Login Credentials

| Role    | Username  | Password     |
|---------|-----------|--------------|
| Admin   | admin     | Admin@123    |
| Cashier | atharva   | Cashier@123  |

## Authentication

All endpoints except `/api/health` and `/api/auth/login` require a JWT token.

**Header:**
```
Authorization: Bearer <token>
```

---

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/health` | No | Health check |
| POST | `/api/auth/login` | No | Login |
| POST | `/api/auth/logout` | Yes | Logout |
| GET | `/api/auth/me` | Yes | Current user |
| POST | `/api/tickets` | Yes | Generate ticket |
| GET | `/api/tickets` | Yes | Recent tickets |
| GET | `/api/dashboard/summary` | Yes | Today's sales + bands |
| GET | `/api/dashboard/revenue/distribution` | Yes | Payment breakdown |
| GET | `/api/dashboard/revenue/weekly` | Yes | Last 7 days revenue |
| GET | `/api/dashboard/monthly-sales` | Yes | Monthly bar chart |
| GET | `/api/dashboard/yearly-revenue` | Yes | Yearly line chart |
| GET | `/api/dashboard/counter-revenue` | Yes | Counter revenue |
| GET | `/api/reports/bands` | Yes | Band reports |
| GET | `/api/reports/cashiers` | Yes | Cashier reports |
| GET | `/api/customers` | Yes | Customer list |
| POST | `/api/customers` | Yes | Add customer |
| GET | `/api/users` | Admin | List users |
| POST | `/api/users` | Admin | Create user |
| GET | `/api/users/{id}` | Admin | Get user |
| PUT | `/api/users/{id}` | Admin | Update user |
| PATCH | `/api/users/{id}/status` | Admin | Activate/deactivate |
| POST | `/api/users/{id}/reset-password` | Admin | Reset password |
| DELETE | `/api/users/{id}` | Admin | Delete user |

---

## Postman Examples

### 1. Health Check

**GET** `http://localhost:8080/api/health`

**Response (200):**
```json
{
  "status": "ok",
  "service": "TenTicket API"
}
```

---

### 2. Login

**POST** `http://localhost:8080/api/auth/login`

**Headers:**
```
Content-Type: application/json
```

**Body:**
```json
{
  "username": "atharva",
  "password": "Cashier@123"
}
```

**Response (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 2,
    "full_name": "Atharva",
    "username": "atharva",
    "email": "atharva@tenticket.com",
    "role": "cashier",
    "status": "active",
    "counter_id": 1,
    "created_at": "2026-06-18T10:00:00Z",
    "updated_at": "2026-06-18T10:00:00Z"
  }
}
```

---

### 3. Generate Ticket (Ticket Counter)

**POST** `http://localhost:8080/api/tickets`

**Headers:**
```
Content-Type: application/json
Authorization: Bearer {{token}}
```

**Body (Full Park - RED Band):**
```json
{
  "customer_name": "Rohit Sharma",
  "mobile_number": "9876543210",
  "address": "Mumbai, Maharashtra",
  "visit_date": "18-06-2026",
  "ticket_type": "full_park",
  "quantity": 2,
  "payment_method": "cash"
}
```

**Body (10 Activities - BLUE Band):**
```json
{
  "customer_name": "Priya Singh",
  "mobile_number": "9123456780",
  "address": "Pune",
  "visit_date": "2026-06-20",
  "ticket_type": "activities_10",
  "quantity": 1,
  "payment_method": "upi"
}
```

**Response (201):**
```json
{
  "message": "Ticket Generated Successfully. Issue RED Band",
  "ticket": {
    "id": 6,
    "customer_id": 1,
    "customer_name": "Rohit Sharma",
    "mobile_number": "9876543210",
    "address": "Mumbai, Maharashtra",
    "visit_date": "2026-06-18",
    "ticket_type": "full_park",
    "ticket_type_label": "Full Park",
    "quantity": 2,
    "unit_price": 500,
    "total_amount": 1000,
    "payment_method": "cash",
    "band_color": "red",
    "issue_band": true,
    "band_message": "Issue RED Band",
    "cashier_id": 2,
    "cashier_name": "Atharva",
    "counter_id": 1,
    "created_at": "2026-06-18T12:30:00Z"
  }
}
```

**Pricing:**
- `full_park` → ₹500 per person → RED band
- `activities_10` → ₹300 per person → BLUE band

---

### 4. Recent Tickets

**GET** `http://localhost:8080/api/tickets?limit=10`

**Headers:**
```
Authorization: Bearer {{token}}
```

**Response (200):**
```json
{
  "count": 5,
  "tickets": [
    {
      "id": 6,
      "customer_name": "Rohit Sharma",
      "mobile_number": "9876543210",
      "visit_date": "2026-06-18",
      "ticket_type": "full_park",
      "ticket_type_label": "Full Park",
      "quantity": 2,
      "unit_price": 500,
      "total_amount": 1000,
      "payment_method": "cash",
      "band_color": "red",
      "issue_band": true,
      "band_message": "Issue RED Band",
      "cashier_name": "Atharva",
      "created_at": "2026-06-18T12:30:00Z"
    }
  ]
}
```

---

### 5. Dashboard Summary (Today's Sales + Bands)

**GET** `http://localhost:8080/api/dashboard/summary`

**Response (200):**
```json
{
  "today_sales": {
    "total_tickets_sold": 245,
    "full_park_tickets": 120,
    "activities_10_tickets": 85
  },
  "band_report": {
    "red_bands_issued": 110,
    "blue_bands_issued": 135
  }
}
```

---

### 6. Revenue Distribution (Donut Chart)

**GET** `http://localhost:8080/api/dashboard/revenue/distribution`

**Response (200):**
```json
{
  "total_revenue": 45000,
  "growth_percentage": 18.2,
  "growth_label": "This Week",
  "payment_breakdown": [
    { "method": "Cash", "amount": 18000, "percentage": 40 },
    { "method": "UPI", "amount": 20000, "percentage": 44.44 },
    { "method": "Card", "amount": 7000, "percentage": 15.56 }
  ],
  "highest_source": "UPI",
  "total_transactions": 1245
}
```

---

### 7. Weekly Revenue (Bar Chart)

**GET** `http://localhost:8080/api/dashboard/revenue/weekly`

**Response (200):**
```json
{
  "growth_percentage": 12.4,
  "growth_label": "This Week",
  "days": [
    { "day": "Thu", "date": "2026-06-12", "revenue": 5200 },
    { "day": "Fri", "date": "2026-06-13", "revenue": 6800 },
    { "day": "Sat", "date": "2026-06-14", "revenue": 12000 },
    { "day": "Sun", "date": "2026-06-15", "revenue": 15000 },
    { "day": "Mon", "date": "2026-06-16", "revenue": 7200 },
    { "day": "Tue", "date": "2026-06-17", "revenue": 8100 },
    { "day": "Wed", "date": "2026-06-18", "revenue": 9500 }
  ]
}
```

---

### 8. Monthly Sales

**GET** `http://localhost:8080/api/dashboard/monthly-sales?year=2026`

**Response (200):**
```json
{
  "year": 2026,
  "months": [
    { "month": "Jan", "month_num": 1, "revenue": 120000 },
    { "month": "Feb", "month_num": 2, "revenue": 145000 },
    { "month": "Mar", "month_num": 3, "revenue": 175000 },
    { "month": "Apr", "month_num": 4, "revenue": 160000 },
    { "month": "May", "month_num": 5, "revenue": 210000 },
    { "month": "Jun", "month_num": 6, "revenue": 240000 }
  ]
}
```

---

### 9. Yearly Revenue

**GET** `http://localhost:8080/api/dashboard/yearly-revenue`

**Response (200):**
```json
{
  "years": [
    { "year": 2022, "revenue": 1200000 },
    { "year": 2023, "revenue": 1700000 },
    { "year": 2024, "revenue": 2200000 },
    { "year": 2025, "revenue": 2900000 }
  ]
}
```

---

### 10. Counter Revenue

**GET** `http://localhost:8080/api/dashboard/counter-revenue`

**Response (200):**
```json
{
  "total_revenue": 1560000,
  "counters": [
    { "id": 1, "name": "Counter 1", "description": "Ticket Collection", "revenue": 420000, "percentage": 26.92 },
    { "id": 2, "name": "Counter 2", "description": "Ticket Collection", "revenue": 350000, "percentage": 22.44 },
    { "id": 3, "name": "Counter 3", "description": "Ticket Collection", "revenue": 510000, "percentage": 32.69 },
    { "id": 4, "name": "Counter 4", "description": "Ticket Collection", "revenue": 280000, "percentage": 17.95 }
  ]
}
```

---

### 11. Band Reports

**GET** `http://localhost:8080/api/reports/bands`

**Response (200):**
```json
{
  "red_bands_issued": 110,
  "blue_bands_issued": 135
}
```

---

### 12. Cashier Reports

**GET** `http://localhost:8080/api/reports/cashiers`

**Response (200):**
```json
{
  "cashiers": [
    { "id": 3, "name": "Rahul", "collection": 12000, "tickets": 45 },
    { "id": 4, "name": "Aman", "collection": 9500, "tickets": 32 },
    { "id": 5, "name": "Sneha", "collection": 8200, "tickets": 28 }
  ]
}
```

---

### 13. Customer Database

**GET** `http://localhost:8080/api/customers?search=rohit`

**Response (200):**
```json
{
  "count": 1,
  "customers": [
    {
      "id": 1,
      "name": "Rohit Sharma",
      "mobile_number": "9876543210",
      "dob": "1998-03-12T00:00:00Z",
      "visit_count": 5,
      "created_at": "2026-06-18T10:00:00Z"
    }
  ]
}
```

**POST** `http://localhost:8080/api/customers`

**Body:**
```json
{
  "name": "Ankit Verma",
  "mobile_number": "9012345678",
  "dob": "15-08-1999",
  "address": "Delhi"
}
```

**Response (201):**
```json
{
  "id": 4,
  "name": "Ankit Verma",
  "mobile_number": "9012345678",
  "dob": "1999-08-15T00:00:00Z",
  "address": "Delhi",
  "visit_count": 0,
  "created_at": "2026-06-18T14:00:00Z"
}
```

---

### 14. User Management (Admin only)

**GET** `http://localhost:8080/api/users?search=sneha&role=cashier`

**Response (200):**
```json
{
  "count": 1,
  "users": [
    {
      "id": 5,
      "full_name": "Sneha",
      "username": "sneha01",
      "email": "sneha@tenticket.com",
      "role": "cashier",
      "status": "active",
      "password": "SNH12345",
      "counter_id": 3,
      "created_at": "2026-06-18T10:00:00Z",
      "updated_at": "2026-06-18T10:00:00Z"
    }
  ]
}
```

**POST** `http://localhost:8080/api/users`

**Body:**
```json
{
  "full_name": "Rahul",
  "username": "rahul02",
  "email": "rahul02@tenticket.com",
  "role": "cashier",
  "counter_id": 2
}
```

**Response (201):**
```json
{
  "id": 6,
  "full_name": "Rahul",
  "username": "rahul02",
  "email": "rahul02@tenticket.com",
  "role": "cashier",
  "status": "active",
  "password": "RAH4K2XP",
  "counter_id": 2,
  "created_at": "2026-06-18T14:30:00Z",
  "updated_at": "2026-06-18T14:30:00Z"
}
```

**PUT** `http://localhost:8080/api/users/6`

**Body:**
```json
{
  "full_name": "Rahul Kumar",
  "email": "rahul.kumar@tenticket.com"
}
```

**PATCH** `http://localhost:8080/api/users/6/status`

**Body:**
```json
{
  "status": "deactivated"
}
```

**POST** `http://localhost:8080/api/users/6/reset-password`

**Response (200):**
```json
{
  "message": "password reset successfully",
  "password": "RAH9X3KM"
}
```

**DELETE** `http://localhost:8080/api/users/6`

**Response (200):**
```json
{
  "message": "user deleted successfully"
}
```

---

## Error Response Format

```json
{
  "error": "Bad Request",
  "message": "customer_name is required"
}
```

Common status codes: `400`, `401`, `403`, `404`, `409`, `500`

---

## Project Structure

```
backend/
├── main.go
├── go.mod
├── .env.example
├── migrations/schema.sql
├── config/config.go
├── database/database.go
├── models/models.go
├── repository/repository.go
├── handlers/handlers.go
├── middleware/middleware.go
├── utils/utils.go
├── utils/jwt.go
└── docs/POSTMAN.md
```
