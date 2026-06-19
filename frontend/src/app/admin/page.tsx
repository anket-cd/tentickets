"use client";

import { useEffect, useState } from "react";
import { AdminShell, StatCard } from "@/components/admin/AdminShell";
import { DonutChart, WeeklyBarChart } from "@/components/charts/Charts";
import { api } from "@/lib/api";
import type { DashboardSummary, RevenueDistribution, WeeklyRevenue } from "@/lib/types";
import { formatCurrency } from "@/lib/utils";

export default function AdminHomePage() {
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [revenue, setRevenue] = useState<RevenueDistribution | null>(null);
  const [weekly, setWeekly] = useState<WeeklyRevenue | null>(null);

  useEffect(() => {
    Promise.all([
      api.dashboardSummary(),
      api.revenueDistribution(),
      api.weeklyRevenue(),
    ]).then(([s, r, w]) => {
      setSummary(s as DashboardSummary);
      setRevenue(r as RevenueDistribution);
      setWeekly(w as WeeklyRevenue);
    });
  }, []);

  const donutData =
    revenue?.payment_breakdown.map((p) => ({ name: p.method, value: p.amount })) ?? [];

  return (
    <AdminShell>
      <section>
        <h2 className="mb-4 text-xl font-bold text-emerald-900">Today&apos;s Sales</h2>
        <div className="grid gap-4 md:grid-cols-3">
          <StatCard title="Total Tickets Sold" value={summary?.today_sales.total_tickets_sold ?? 0} />
          <StatCard title="Full Park Tickets" value={summary?.today_sales.full_park_tickets ?? 0} />
          <StatCard title="10 Activities Tickets" value={summary?.today_sales.activities_10_tickets ?? 0} />
        </div>
      </section>

      <section className="mt-8">
        <h2 className="mb-4 text-xl font-bold text-emerald-900">Revenue Analytics</h2>
        <div className="grid gap-6 lg:grid-cols-2">
          <div className="card">
            <div className="mb-2 flex items-start justify-between">
              <div>
                <h3 className="font-bold">Revenue Distribution</h3>
                <p className="text-sm text-slate-500">Payment source analytics</p>
              </div>
              <span className="rounded-lg bg-emerald-100 px-3 py-1 text-xs font-semibold text-emerald-800">
                Total {formatCurrency(revenue?.total_revenue ?? 0)}
              </span>
            </div>
            <DonutChart data={donutData} total={revenue?.total_revenue ?? 0} />
            <div className="mt-2 space-y-2">
              {revenue?.payment_breakdown.map((p, i) => (
                <div key={p.method} className="flex justify-between text-sm">
                  <span className="flex items-center gap-2">
                    <span className="h-2 w-2 rounded-full" style={{ background: ["#16a34a", "#2563eb", "#f97316"][i] }} />
                    {p.method}
                  </span>
                  <span>{formatCurrency(p.amount)} ({p.percentage}%)</span>
                </div>
              ))}
            </div>
            <div className="mt-4 grid grid-cols-2 gap-2 text-sm">
              <div className="rounded-lg bg-slate-50 p-2">Highest Source: <strong>{revenue?.highest_source}</strong></div>
              <div className="rounded-lg bg-slate-50 p-2">Transactions: <strong>{revenue?.total_transactions}</strong></div>
            </div>
          </div>

          <div className="card">
            <div className="mb-2 flex items-start justify-between">
              <div>
                <h3 className="font-bold">Weekly Revenue</h3>
                <p className="text-sm text-slate-500">Revenue performance overview</p>
              </div>
              <span className="rounded-lg bg-sky-100 px-3 py-1 text-xs font-semibold text-sky-800">
                Growth +{weekly?.growth_percentage ?? 0}%
              </span>
            </div>
            <WeeklyBarChart data={weekly?.days ?? []} />
          </div>
        </div>
      </section>

      <section className="mt-8">
        <h2 className="mb-4 text-xl font-bold text-emerald-900">Band Reports</h2>
        <div className="grid gap-4 md:grid-cols-2">
          <StatCard title="Red Bands Issued" value={summary?.band_report.red_bands_issued ?? 0} />
          <StatCard title="Blue Bands Issued" value={summary?.band_report.blue_bands_issued ?? 0} />
        </div>
      </section>
    </AdminShell>
  );
}
