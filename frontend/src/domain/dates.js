export const pad = (n) => String(n).padStart(2, "0");
export const iso = (d) =>
  d.getFullYear() + "-" + pad(d.getMonth() + 1) + "-" + pad(d.getDate());
export const day = (s) => new Date(s + "T12:00:00");
export const today = () => day(iso(new Date()));
export const atMonth = (d, n) => {
  const a = new Date(d.getFullYear(), d.getMonth() + n, 1, 12);
  const last = new Date(a.getFullYear(), a.getMonth() + 1, 0).getDate();
  a.setDate(Math.min(last, d.getDate()));
  return a;
};
export function nextDue(s, now = today()) {
  const a = day(s.firstDue);
  if (a >= now) return a;
  const delta =
    (now.getFullYear() - a.getFullYear()) * 12 + now.getMonth() - a.getMonth();
  const n = Math.floor(delta / s.months) * s.months;
  const d = atMonth(a, n);
  return d >= now ? d : atMonth(a, n + s.months);
}
export const daysLeft = (d) => Math.round((d - today()) / 86400000);
export const countdown = (d) => {
  const n = daysLeft(d);
  return n === 0 ? "Сегодня" : n === 1 ? "Завтра" : "Через " + n + " дн.";
};
