"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { clearAuth, getUser } from "@/lib/auth";
import { api } from "@/lib/api";
import type { User } from "@/lib/types";
import { cn } from "@/lib/utils";
import { useEffect, useState } from "react";

const links = [
  { href: "/admin", label: "Home" },
  { href: "/admin/reports", label: "Reports" },
  { href: "/admin/support", label: "Support" },
  { href: "/admin/users", label: "Users" },
];

export function AdminShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    const u = getUser<User>();
    if (!u || u.role !== "admin") {
      router.replace("/login");
      return;
    }
    setUser(u);
  }, [router]);

  async function logout() {
    try {
      await api.logout();
    } finally {
      clearAuth();
      router.push("/login");
    }
  }

  return (
    <div className="min-h-screen bg-slate-100">
      <header className="bg-black text-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-4">
          <div>
            <p className="text-xl font-bold">TenTicket</p>
            <p className="text-xs text-emerald-400">Smart Ticket Management</p>
          </div>
          <nav className="flex gap-6 text-sm">
            {links.map((l) => (
              <Link
                key={l.href}
                href={l.href}
                className={cn(
                  "hover:text-emerald-400",
                  pathname === l.href && "font-semibold text-emerald-400",
                )}
              >
                {l.label}
              </Link>
            ))}
          </nav>
        </div>
      </header>
      <div className="mx-auto max-w-7xl px-4 py-6">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-emerald-900">Reports Dashboard</h1>
            <p className="text-slate-500">Welcome back{user ? `, ${user.full_name}` : ""}</p>
          </div>
          <button onClick={logout} className="btn-danger rounded-xl px-5 py-2">
            Logout
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}

export function StatCard({ title, value }: { title: string; value: number | string }) {
  return (
    <div className="card text-center">
      <p className="text-sm font-medium text-slate-600">{title}</p>
      <p className="stat-value mt-2">{value}</p>
    </div>
  );
}
