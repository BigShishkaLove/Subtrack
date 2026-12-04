export const categories = [
  "Музыка",
  "Видео",
  "Работа",
  "Облако",
  "Дизайн",
  "Обучение",
  "Игры",
  "Другое",
];
export const money = (n) =>
  new Intl.NumberFormat("ru-RU", { maximumFractionDigits: 2 }).format(n) + " ₽";
export const plural = (n, one, few, many) =>
  n % 10 === 1 && n % 100 !== 11
    ? one
    : n % 10 >= 2 && n % 10 <= 4 && !(n % 100 >= 12 && n % 100 <= 14)
      ? few
      : many;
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
export const dateText = (d, full = false) =>
  d
    .toLocaleDateString("ru-RU", {
      day: "numeric",
      month: full ? "long" : "short",
    })
    .replace(/\.$/, "");
export const period = (n) =>
  n === 1
    ? "Ежемесячно"
    : n === 12
      ? "Ежегодно"
      : "Раз в " + n + " " + plural(n, "месяц", "месяца", "месяцев");
export const daysLeft = (d) => Math.round((d - today()) / 86400000);
export const countdown = (d) => {
  const n = daysLeft(d);
  return n === 0 ? "Сегодня" : n === 1 ? "Завтра" : "Через " + n + " дн.";
};
export const monthly = (s) => s.amount / s.months;
export const read = (k, fallback) => {
  try {
    return JSON.parse(localStorage.getItem("subtrack." + k)) ?? fallback;
  } catch {
    return fallback;
  }
};
export const stash = (k, v) =>
  localStorage.setItem("subtrack." + k, JSON.stringify(v));
export const hosted = import.meta.env.VITE_SITES_ACCOUNT === "1";
export async function api(path, method = "GET", data) {
  const r = await fetch("/api/v1/" + path, {
    method,
    headers: data ? { "Content-Type": "application/json" } : {},
    credentials: "same-origin",
    body: data ? JSON.stringify(data) : undefined,
  });
  if (r.status === 204) return null;
  if ((r.status === 401 || (hosted && r.headers.get("content-type")?.includes("text/html"))) && !["login", "register"].includes(path)) {
    window.dispatchEvent(new Event("subtrack:expired"));
    throw Object.assign(new Error("Войдите в аккаунт"), {status: 401});
  }
  const j = await r.json().catch(() => { throw new Error("Сервер временно недоступен"); });
  if (!r.ok)
    throw Object.assign(new Error(j.error || "Ошибка сервера"), {
      status: r.status,
    });
  return j;
}