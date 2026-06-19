"use client";

import { useEffect, useState } from "react";
import { AdminShell, StatCard } from "@/components/admin/AdminShell";
import { api } from "@/lib/api";
import type { CashierReport, Customer } from "@/lib/types";
import { formatCurrency, formatDob } from "@/lib/utils";

type BandReportType = { red_bands_issued: number; blue_bands_issued: number };

export default function SupportPage() {
  const [bands, setBands] = useState<BandReportType | null>(null);
  const [cashiers, setCashiers] = useState<CashierReport[]>([]);
  const [customers, setCustomers] = useState<Customer[]>([]);

  useEffect(() => {
    Promise.all([api.bandReports(), api.cashierReports(), api.listCustomers()]).then(
      ([b, c, cust]) => {
        setBands(b as BandReportType);
        setCashiers((c as { cashiers: CashierReport[] }).cashiers);
        setCustomers((cust as { customers: Customer[] }).customers);
      },
    );
  }, []);

  return (
    <AdminShell>
      <section>
        <h2 className="mb-4 text-xl font-bold">Band Reports</h2>
        <div className="grid gap-4 md:grid-cols-2">
          <StatCard title="Red Bands Issued" value={bands?.red_bands_issued ?? 0} />
          <StatCard title="Blue Bands Issued" value={bands?.blue_bands_issued ?? 0} />
        </div>
      </section>

      <div className="mt-8 grid gap-6 lg:grid-cols-2">
        <section className="card">
          <h2 className="mb-4 text-xl font-bold">Cashier Reports</h2>
          <div className="space-y-4">
            {cashiers.map((c) => (
              <div key={c.id} className="flex items-center justify-between border-b border-slate-100 pb-3">
                <div>
                  <p className="font-semibold">{c.name}</p>
                  <p className="text-sm text-emerald-700">Collection: {formatCurrency(c.collection)}</p>
                </div>
                <p className="text-sm text-slate-500">{c.tickets} Tickets</p>
              </div>
            ))}
            {cashiers.length === 0 && <p className="text-slate-400">No cashier data</p>}
          </div>
        </section>

        <section className="card overflow-x-auto">
          <h2 className="mb-4 text-xl font-bold">Customer Database</h2>
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b text-slate-500">
                <th className="py-2">Name</th>
                <th>Mobile</th>
                <th>DOB</th>
                <th>Visits</th>
              </tr>
            </thead>
            <tbody>
              {customers.map((c) => (
                <tr key={c.id} className="border-b border-slate-100">
                  <td className="py-2">{c.name}</td>
                  <td>{c.mobile_number}</td>
                  <td>{formatDob(c.dob)}</td>
                  <td>{c.visit_count} Visits</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      </div>
    </AdminShell>
  );
}
