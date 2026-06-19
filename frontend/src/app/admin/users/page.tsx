"use client";

import { FormEvent, useEffect, useState } from "react";
import { AdminShell } from "@/components/admin/AdminShell";
import { api, ApiError } from "@/lib/api";
import type { User } from "@/lib/types";

export default function UsersPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [search, setSearch] = useState("");
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  async function load() {
    const res = await api.listUsers(search);
    setUsers(res.users as User[]);
  }

  useEffect(() => {
    load();
  }, [search]);

  async function handleAdd(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setError("");
    setMessage("");
    const fd = new FormData(e.currentTarget);
    try {
      const res = await api.createCashier({
        full_name: fd.get("full_name"),
        username: fd.get("username"),
        email: fd.get("email"),
        counter_id: Number(fd.get("counter_id")) || undefined,
      });
      setMessage(`Cashier created. Password: ${(res.user as User).password}`);
      (e.target as HTMLFormElement).reset();
      load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Failed to create user");
    }
  }

  async function toggleStatus(u: User) {
    const next = u.status === "active" ? "deactivated" : "active";
    await api.updateUserStatus(u.id, next);
    load();
  }

  async function resetPwd(id: number) {
    const res = await api.resetPassword(id);
    setMessage(`New password: ${res.password}`);
    load();
  }

  async function remove(id: number) {
    if (!confirm("Delete this user?")) return;
    await api.deleteUser(id);
    load();
  }

  return (
    <AdminShell>
      <div className="mb-6">
        <h2 className="text-2xl font-bold text-emerald-900">User Management</h2>
        <p className="text-slate-500">Manage admins and cashiers</p>
      </div>

      <div className="mb-6 flex gap-4">
        <input
          className="input max-w-md"
          placeholder="Search user..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </div>

      <div className="card mb-6">
        <h3 className="font-bold">Add New Cashier</h3>
        <p className="mb-4 text-sm text-slate-500">Only admin can create cashier accounts</p>
        <form onSubmit={handleAdd} className="grid gap-4 md:grid-cols-4">
          <input name="full_name" className="input" placeholder="Full Name" required />
          <input name="username" className="input" placeholder="Username" required />
          <input name="email" type="email" className="input" placeholder="Email" required />
          <input name="counter_id" type="number" className="input" placeholder="Counter ID (1-4)" min={1} max={4} />
          <button type="submit" className="btn-primary md:col-span-4 md:ml-auto md:w-auto md:px-8">
            Add Cashier
          </button>
        </form>
        {message && <p className="mt-3 text-sm text-emerald-700">{message}</p>}
        {error && <p className="mt-3 text-sm text-red-600">{error}</p>}
      </div>

      <div className="card overflow-x-auto">
        <h3 className="mb-4 font-bold">Existing Users</h3>
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b text-slate-500">
              <th className="py-2">Name</th>
              <th>Username</th>
              <th>Role</th>
              <th>Status</th>
              <th>Password</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id} className="border-b border-slate-100">
                <td className="py-3">{u.full_name}</td>
                <td>{u.username}</td>
                <td className="capitalize">{u.role}</td>
                <td>
                  <span className={`rounded-full px-2 py-0.5 text-xs ${u.status === "active" ? "bg-emerald-100 text-emerald-800" : "bg-slate-200"}`}>
                    {u.status}
                  </span>
                </td>
                <td className="font-mono text-xs">{u.password || "—"}</td>
                <td className="space-x-1">
                  <button onClick={() => resetPwd(u.id)} className="rounded bg-orange-500 px-2 py-1 text-xs text-white">Reset</button>
                  <button onClick={() => toggleStatus(u)} className="rounded bg-purple-600 px-2 py-1 text-xs text-white">
                    {u.status === "active" ? "Deactivate" : "Activate"}
                  </button>
                  {u.role !== "admin" && (
                    <button onClick={() => remove(u.id)} className="rounded bg-red-500 px-2 py-1 text-xs text-white">Delete</button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </AdminShell>
  );
}
