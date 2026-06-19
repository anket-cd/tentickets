"use client";

import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, ApiError } from "@/lib/api";
import { clearAuth, getUser } from "@/lib/auth";
import type { Ticket, User } from "@/lib/types";
import { TICKET_PRICES } from "@/lib/types";
import { cn, formatCurrency, formatDateInput } from "@/lib/utils";

type TicketType = "full_park" | "activities_10";

export default function CashierPage() {
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [ticketType, setTicketType] = useState<TicketType>("full_park");
  const [quantity, setQuantity] = useState(1);
  const [payment, setPayment] = useState("cash");
  const [visitDate, setVisitDate] = useState(formatDateInput(new Date()));
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [recent, setRecent] = useState<Ticket[]>([]);

  const unitPrice = TICKET_PRICES[ticketType];
  const total = unitPrice * quantity;
  const bandMsg = ticketType === "full_park" ? "Issue RED Band" : "Issue BLUE Band";

  useEffect(() => {
    const u = getUser<User>();
    if (!u || u.role !== "cashier") {
      router.replace("/login");
      return;
    }
    setUser(u);
    loadRecent();
  }, [router]);

  async function loadRecent() {
    try {
      const res = await api.listTickets(8);
      setRecent(res.tickets as Ticket[]);
    } catch {
      /* ignore */
    }
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);
    setError("");
    setMessage("");
    const fd = new FormData(e.currentTarget);

    try {
      const res = await api.createTicket({
        customer_name: fd.get("customer_name"),
        mobile_number: fd.get("mobile_number"),
        address: fd.get("address"),
        visit_date: visitDate,
        ticket_type: ticketType,
        quantity,
        payment_method: payment,
      });
      setMessage(res.message);
      (e.target as HTMLFormElement).reset();
      setQuantity(1);
      setVisitDate(formatDateInput(new Date()));
      loadRecent();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Failed to generate ticket");
    } finally {
      setLoading(false);
    }
  }

  async function logout() {
    try {
      await api.logout();
    } finally {
      clearAuth();
      router.push("/login");
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-emerald-50 via-green-50 to-emerald-100">
      <header className="flex items-center justify-between px-6 py-4">
        <h1 className="text-2xl font-bold">Ticket Counter</h1>
        <div className="flex items-center gap-4 text-sm">
          <div className="text-right">
            <p className="font-semibold">{user?.full_name}</p>
            <p className="text-slate-500 capitalize">{user?.role}</p>
          </div>
          <button onClick={logout} className="font-medium text-red-600 hover:underline">
            Logout
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-4xl px-4 pb-10">
        <form onSubmit={handleSubmit} className="card space-y-6">
          <div className="grid gap-4 sm:grid-cols-2">
            <input name="customer_name" className="input" placeholder="Customer Name" required />
            <input name="mobile_number" className="input" placeholder="Mobile Number" required pattern="[6-9][0-9]{9}" />
            <input name="address" className="input sm:col-span-2" placeholder="Address" />
            <input type="text" className="input" value={visitDate} onChange={(e) => setVisitDate(e.target.value)} placeholder="dd-mm-yyyy" required />
          </div>

          <div>
            <p className="mb-3 font-semibold">Select Ticket</p>
            <div className="grid gap-4 sm:grid-cols-2">
              {(
                [
                  ["full_park", "Full Park", 500],
                  ["activities_10", "10 Activities", 300],
                ] as const
              ).map(([type, label, price]) => (
                <button
                  key={type}
                  type="button"
                  onClick={() => setTicketType(type)}
                  className={cn(
                    "rounded-2xl border-2 p-6 text-left transition",
                    ticketType === type ? "border-emerald-600 bg-emerald-50" : "border-slate-200 bg-white",
                  )}
                >
                  <p className="text-lg font-bold">{label}</p>
                  <p className="mt-2 text-2xl font-bold text-emerald-800">{formatCurrency(price)}</p>
                </button>
              ))}
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <label className="mb-2 block text-sm font-medium">Quantity / No. of Persons</label>
              <div className="flex items-center gap-3">
                <button type="button" className="rounded-lg border px-3 py-1" onClick={() => setQuantity(Math.max(1, quantity - 1))}>−</button>
                <span className="w-8 text-center font-bold">{quantity}</span>
                <button type="button" className="rounded-lg border px-3 py-1" onClick={() => setQuantity(quantity + 1)}>+</button>
              </div>
            </div>
            <div>
              <label className="mb-2 block text-sm font-medium">Payment Method</label>
              <select className="input" value={payment} onChange={(e) => setPayment(e.target.value)}>
                <option value="cash">Cash</option>
                <option value="upi">UPI</option>
                <option value="card">Card</option>
              </select>
            </div>
          </div>

          <div className="rounded-xl bg-emerald-50 p-4 text-sm">
            <p><span className="font-medium">Ticket Type:</span> {ticketType}</p>
            <p><span className="font-medium">Quantity:</span> {quantity}</p>
            <p><span className="font-medium">Total:</span> {formatCurrency(total)}</p>
            <p className="mt-1 font-semibold text-emerald-700">{bandMsg}</p>
          </div>

          {error && <p className="text-sm text-red-600">{error}</p>}
          <button type="submit" disabled={loading} className="btn-primary w-full py-3 text-lg">
            {loading ? "Generating..." : "Generate Ticket"}
          </button>
        </form>

        {message && (
          <div className="mt-4 rounded-xl border border-emerald-200 bg-white p-4 text-center font-medium text-emerald-700">
            {message}
          </div>
        )}

        <section className="mt-8">
          <h2 className="mb-4 text-xl font-bold">Recent Tickets</h2>
          <div className="card overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b text-slate-500">
                  <th className="py-2">Customer</th>
                  <th>Type</th>
                  <th>Qty</th>
                  <th>Total</th>
                  <th>Band</th>
                </tr>
              </thead>
              <tbody>
                {recent.map((t) => (
                  <tr key={t.id} className="border-b border-slate-100">
                    <td className="py-3">{t.customer_name}</td>
                    <td>{t.ticket_type_label}</td>
                    <td>{t.quantity}</td>
                    <td>{formatCurrency(t.total_amount)}</td>
                    <td className="capitalize">{t.band_color}</td>
                  </tr>
                ))}
                {recent.length === 0 && (
                  <tr><td colSpan={5} className="py-4 text-center text-slate-400">No tickets yet</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      </main>
    </div>
  );
}
