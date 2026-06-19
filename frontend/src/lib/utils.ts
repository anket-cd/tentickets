export function formatCurrency(n: number) {
  return `₹ ${n.toLocaleString("en-IN")}`;
}

export function formatDateInput(d: Date) {
  const dd = String(d.getDate()).padStart(2, "0");
  const mm = String(d.getMonth() + 1).padStart(2, "0");
  const yyyy = d.getFullYear();
  return `${dd}-${mm}-${yyyy}`;
}

export function formatDob(iso?: string) {
  if (!iso) return "—";
  const d = new Date(iso);
  return formatDateInput(d);
}

export function cn(...classes: (string | false | undefined)[]) {
  return classes.filter(Boolean).join(" ");
}
