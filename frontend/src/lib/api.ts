import { getToken, clearAuth } from "./auth";

// Use same-origin /api — Next.js proxies to Go backend (see next.config.ts rewrites).
// This avoids browser CORS issues entirely.
const API_URL = process.env.NEXT_PUBLIC_API_URL || "/api";

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

type RequestOptions = RequestInit & { skipAuthRedirect?: boolean };

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { skipAuthRedirect, ...fetchOptions } = options;
  const token = getToken();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(fetchOptions.headers as Record<string, string>),
  };
  if (token) headers.Authorization = `Bearer ${token}`;

  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, { ...fetchOptions, headers });
  } catch (err) {
    const msg = err instanceof Error ? err.message : "network error";
    throw new ApiError(
      `Cannot reach backend (${msg}). In a new terminal run: cd backend && go run main.go`,
      0,
    );
  }

  const data = await res.json().catch(() => ({}));

  if (res.status === 401 && !skipAuthRedirect) {
    clearAuth();
    if (typeof window !== "undefined" && !window.location.pathname.includes("/login")) {
      window.location.href = "/login";
    }
  }

  if (!res.ok) {
    throw new ApiError(
      (data as { message?: string }).message ||
        (data as { error?: string }).error ||
        "Request failed",
      res.status,
    );
  }
  return data as T;
}

export const api = {
  health: () => request<{ status: string }>("/health"),

  login: (username: string, password: string) =>
    request<{ token: string; dashboard: string; user: unknown }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
      skipAuthRedirect: true,
    }),

  logout: () => request("/auth/logout", { method: "POST" }),

  me: () => request<unknown>("/auth/me"),

  createTicket: (body: unknown) =>
    request<{ message: string; ticket: unknown }>("/tickets", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  listTickets: (limit = 10) => request<{ tickets: unknown[] }>(`/tickets?limit=${limit}`),

  dashboardSummary: () => request<unknown>("/dashboard/summary"),
  revenueDistribution: () => request<unknown>("/dashboard/revenue/distribution"),
  weeklyRevenue: () => request<unknown>("/dashboard/revenue/weekly"),
  monthlySales: (year?: number) =>
    request<unknown>(`/dashboard/monthly-sales${year ? `?year=${year}` : ""}`),
  yearlyRevenue: () => request<unknown>("/dashboard/yearly-revenue"),
  counterRevenue: () => request<unknown>("/dashboard/counter-revenue"),

  bandReports: () => request<unknown>("/reports/bands"),
  cashierReports: () => request<{ cashiers: unknown[] }>("/reports/cashiers"),
  listCustomers: (search = "") =>
    request<{ customers: unknown[] }>(`/customers?search=${encodeURIComponent(search)}`),

  listUsers: (search = "", role = "all") =>
    request<{ users: unknown[] }>(
      `/users?search=${encodeURIComponent(search)}&role=${role}`,
    ),

  createCashier: (body: unknown) =>
    request<{ message: string; user: unknown }>("/cashiers", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  updateUser: (id: number, body: unknown) =>
    request(`/users/${id}`, { method: "PUT", body: JSON.stringify(body) }),

  updateUserStatus: (id: number, status: string) =>
    request(`/users/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    }),

  resetPassword: (id: number) =>
    request<{ password: string }>(`/users/${id}/reset-password`, { method: "POST" }),

  deleteUser: (id: number) =>
    request(`/users/${id}`, { method: "DELETE" }),
};
