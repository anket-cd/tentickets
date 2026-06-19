"use client";

import { useEffect, useState } from "react";
import { AdminShell } from "@/components/admin/AdminShell";
import {
  CounterDonut,
  COUNTER_COLORS,
  MonthlyBarChart,
  YearlyLineChart,
} from "@/components/charts/Charts";
import { api } from "@/lib/api";
import type { CounterRevenue, MonthlySales, YearlyRevenue } from "@/lib/types";
import { formatCurrency } from "@/lib/utils";

export default function ReportsPage() {
  const [monthly, setMonthly] = useState<MonthlySales | null>(null);
  const [yearly, setYearly] = useState<YearlyRevenue | null>(null);
  const [counters, setCounters] = useState<CounterRevenue | null>(null);

  useEffect(() => {
    Promise.all([api.monthlySales(), api.yearlyRevenue(), api.counterRevenue()]).then(
      ([m, y, c]) => {
        setMonthly(m as MonthlySales);
        setYearly(y as YearlyRevenue);
        setCounters(c as CounterRevenue);
      },
    );
  }, []);

  const counterChart =
    counters?.counters.map((c, i) => ({
      name: c.name,
      value: c.revenue,
      color: COUNTER_COLORS[i % COUNTER_COLORS.length],
    })) ?? [];

  return (
    <AdminShell>
      <div className="grid gap-6 lg:grid-cols-2">
        <div className="card">
          <h3 className="font-bold">Monthly Sales</h3>
          <p className="mb-4 text-sm text-slate-500">Revenue growth month-wise</p>
          <MonthlyBarChart data={monthly?.months ?? []} />
        </div>
        <div className="card">
          <h3 className="font-bold">Yearly Revenue</h3>
          <p className="mb-4 text-sm text-slate-500">Annual revenue analytics</p>
          <YearlyLineChart data={yearly?.years ?? []} />
        </div>
      </div>

      <div className="card mt-6">
        <h3 className="font-bold">Ticket Counter Revenue</h3>
        <p className="mb-4 text-sm text-slate-500">Revenue distribution across all counters</p>
        <div className="grid items-center gap-6 lg:grid-cols-2">
          <CounterDonut data={counterChart} />
          <div className="space-y-3">
            {counters?.counters.map((c, i) => (
              <div key={c.id} className="flex items-center justify-between rounded-xl border p-3">
                <div className="flex items-center gap-3">
                  <span className="h-3 w-3 rounded-full" style={{ background: COUNTER_COLORS[i] }} />
                  <div>
                    <p className="font-semibold">{c.name}</p>
                    <p className="text-xs text-slate-500">{c.description}</p>
                  </div>
                </div>
                <p className="font-bold text-emerald-800">{formatCurrency(c.revenue)}</p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </AdminShell>
  );
}
