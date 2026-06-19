export type User = {
  id: number;
  full_name: string;
  username: string;
  email: string;
  role: "admin" | "cashier";
  status: "active" | "deactivated";
  password?: string;
  counter_id?: number;
};

export type LoginResponse = {
  token: string;
  dashboard: "/admin" | "/cashier";
  user: User;
};

export type Ticket = {
  id: number;
  customer_name: string;
  mobile_number: string;
  address?: string;
  visit_date: string;
  ticket_type: "full_park" | "activities_10";
  ticket_type_label: string;
  quantity: number;
  unit_price: number;
  total_amount: number;
  payment_method: string;
  band_color: string;
  band_message?: string;
  issue_band: boolean;
  cashier_name?: string;
  created_at: string;
};

export type DashboardSummary = {
  today_sales: {
    total_tickets_sold: number;
    full_park_tickets: number;
    activities_10_tickets: number;
  };
  band_report: {
    red_bands_issued: number;
    blue_bands_issued: number;
  };
};

export type RevenueDistribution = {
  total_revenue: number;
  growth_percentage: number;
  growth_label: string;
  payment_breakdown: { method: string; amount: number; percentage: number }[];
  highest_source: string;
  total_transactions: number;
};

export type WeeklyRevenue = {
  growth_percentage: number;
  growth_label: string;
  days: { day: string; date: string; revenue: number }[];
};

export type MonthlySales = {
  year: number;
  months: { month: string; month_num: number; revenue: number }[];
};

export type YearlyRevenue = {
  years: { year: number; revenue: number }[];
};

export type CounterRevenue = {
  total_revenue: number;
  counters: {
    id: number;
    name: string;
    description: string;
    revenue: number;
    percentage: number;
  }[];
};

export type CashierReport = {
  id: number;
  name: string;
  collection: number;
  tickets: number;
};

export type Customer = {
  id: number;
  name: string;
  mobile_number: string;
  dob?: string;
  address?: string;
  visit_count: number;
};

export const TICKET_PRICES = {
  full_park: 500,
  activities_10: 300,
} as const;

export const PAYMENT_COLORS = ["#16a34a", "#2563eb", "#f97316"] as const;
