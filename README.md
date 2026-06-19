# TenTickets

Smart ticket management system — monorepo with **frontend** and **backend**.

```
tentickets/
├── frontend/     → Next.js dashboard (port 3000)
├── backend/      → Go API + MySQL (port 8080)
└── README.md     → This guide
```

---

## Prerequisites

Install these before starting:

| Tool | Version | Check |
|------|---------|-------|
| **Node.js** | 18+ | `node -v` |
| **npm** | 9+ | `npm -v` |
| **Go** | 1.22+ | `go version` |
| **MySQL** | 8+ | `mysql --version` |

---

## Step 1 — Clone / open project

```bash
cd ~/My-Home/Self/tentickets
```

---

## Step 2 — Set up MySQL database

```bash
mysql -u root -p < backend/migrations/schema.sql
```

This creates database `tenticket` with tables: `users`, `tickets`, `customers`, `counters`.

---

## Step 3 — Configure backend

```bash
cd backend
cp .env.example .env
```

Edit `backend/.env`:

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=tenticket

JWT_SECRET=your-long-random-secret
CORS_ORIGIN=http://localhost:3000

# First admin (created once when users table is empty)
ADMIN_USERNAME=admin
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=Admin@12345
SEED_ON_STARTUP=true
SEED_SAMPLE_DATA=false
```

---

## Step 4 — Start backend

```bash
cd backend
go mod download
go run main.go
```

You should see:

```
TenTicket API running on http://localhost:8080
seed: admin "admin" created from .env
```

Test: open http://localhost:8080/api/health

---

## Step 5 — Configure frontend

Open a **new terminal**:

```bash
cd ~/My-Home/Self/tentickets/frontend
cp .env.local.example .env.local
```

`frontend/.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

---

## Step 6 — Install & start frontend

```bash
cd frontend
npm install
npm run dev
```

Open **http://localhost:3000**

---

## Step 7 — Login as admin

1. Go to http://localhost:3000/login
2. Username: `admin` (from `backend/.env`)
3. Password: value of `ADMIN_PASSWORD` in `.env`
4. You are redirected to **Admin Dashboard** (`/admin`)

---

## Step 8 — Add a cashier (admin only)

1. In admin panel, click **Users** in the nav
2. Fill **Add New Cashier** form:
   - Full Name: `Atharva`
   - Username: `atharva`
   - Email: `atharva@example.com`
   - Counter ID: `1`
3. Click **Add Cashier**
4. Copy the generated password shown on screen

---

## Step 9 — Login as cashier

1. Logout from admin
2. Login with cashier username + password
3. You are redirected to **Ticket Counter** (`/cashier`)
4. Generate tickets — Full Park (₹500, RED band) or 10 Activities (₹300, BLUE band)

---

## App pages

| URL | Role | Screen |
|-----|------|--------|
| `/login` | All | Sign in |
| `/cashier` | Cashier | Ticket counter |
| `/admin` | Admin | Today's sales + revenue charts |
| `/admin/reports` | Admin | Monthly / yearly / counter charts |
| `/admin/support` | Admin | Bands, cashiers, customers |
| `/admin/users` | Admin | Add & manage cashiers |

---

## Daily development (2 terminals)

**Terminal 1 — Backend:**
```bash
cd ~/My-Home/Self/tentickets/backend
go run main.go
```

**Terminal 2 — Frontend:**
```bash
cd ~/My-Home/Self/tentickets/frontend
npm run dev
```

---

## Troubleshooting

| Problem | Fix |
|---------|-----|
| **Cannot reach backend** | Backend not running OR **port mismatch**. Backend must use `PORT=8080` in `backend/.env` and frontend `BACKEND_URL=http://127.0.0.1:8080` in `frontend/.env.local`. Restart both after changing. |
| Login fails with correct password | Run `npm run reset-admin` from project root, restart backend |
| **Backend connected** not shown on login | Start backend: `npm run backend` from project root |

### Port mismatch (common!)

If `backend/.env` has `PORT=8090` but frontend expects `8080`, login will fail.

**Fix:** set in `backend/.env`:
```
PORT=8080
```

And in `frontend/.env.local`:
```
BACKEND_URL=http://127.0.0.1:8080
NEXT_PUBLIC_API_URL=/api
```

Then **restart both** backend and frontend (`Ctrl+C` and start again).

---

## API docs

- Postman collection: `backend/docs/TenTicket.postman_collection.json`
- Full API reference: `backend/docs/POSTMAN.md`

---

## Production build

```bash
# Backend
cd backend && go build -o tentickets-api .

# Frontend
cd frontend && npm run build && npm start
```
