"use client";

import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, ApiError } from "@/lib/api";
import { setAuth } from "@/lib/auth";
import type { LoginResponse } from "@/lib/types";

export default function LoginPage() {
  const router = useRouter();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [backendOk, setBackendOk] = useState<boolean | null>(null);

  useEffect(() => {
    api.health()
      .then(() => setBackendOk(true))
      .catch(() => setBackendOk(false));
  }, []);

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);
    setError("");
    const fd = new FormData(e.currentTarget);
    const username = String(fd.get("username"));
    const password = String(fd.get("password"));

    try {
      const res = (await api.login(username, password)) as LoginResponse;
      setAuth(res.token, res.user);
      router.push(res.dashboard);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError("Login failed — check username and password");
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-emerald-50 via-white to-slate-100 p-4">
      <div className="w-full max-w-md card">
        <div className="mb-6 text-center">
          <h1 className="text-3xl font-bold text-emerald-900">TenTicket</h1>
          <p className="mt-1 text-sm text-slate-500">Smart Ticket Management</p>
        </div>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="mb-1 block text-sm font-medium">Username</label>
            <input name="username" className="input" required placeholder="admin" />
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium">Password</label>
            <input name="password" type="password" className="input" required />
          </div>
          {backendOk === false && (
            <p className="rounded-lg bg-amber-50 p-3 text-sm text-amber-800">
              Backend offline. Open a terminal and run:{" "}
              <code className="font-mono">cd backend && go run main.go</code>
            </p>
          )}
          {backendOk === true && (
            <p className="text-xs text-emerald-600">Backend connected</p>
          )}
          {error && <p className="text-sm text-red-600">{error}</p>}
          <button type="submit" disabled={loading} className="btn-primary w-full">
            {loading ? "Signing in..." : "Sign In"}
          </button>
        </form>
      </div>
    </div>
  );
}
