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
export function sample(catalog) {
  const ids = [
    "spotify",
    "netflix",
    "figma",
    "youtube",
    "icloud",
    "notion",
    "yandex-plus",
  ];
  const amounts = [299, 799, 1200, 399, 149, 4800, 449];
  const offsets = [2, 4, 6, 9, 13, 16, 19];
  return ids
      .map((id, i) => {
        const entry = catalog.find((c) => c.id === id);
        if (!entry) return null;
        const first = today();
        first.setDate(first.getDate() + offsets[i]);
        const start = atMonth(today(), [-9, -7, -3, -5, -5, -1, 0][i]);
        start.setDate(1);
        const cycle = i === 5 ? 12 : 1;
        const anchor = new Date(first);
        let offset = cycle;
        while (atMonth(anchor, -offset) >= start) {
          first.setTime(atMonth(anchor, -offset).getTime());
          offset += cycle;
        }
        return {
          id: i + 1,
          service: id,
          name: entry.name,
          category: entry.category,
          amount: amounts[i],
          months: i === 5 ? 12 : 1,
          firstDue: iso(first),
          started: iso(start),
        };
      })
      .filter(Boolean);
}
export const read = (k, fallback) => {
  try {
    return JSON.parse(localStorage.getItem("subtrack." + k)) ?? fallback;
  } catch {
    return fallback;
  }
};
export const stash = (k, v) =>
    localStorage.setItem("subtrack." + k, JSON.stringify(v));
export async function api(path, method = "GET", data) {
  const r = await fetch("/api/v1/" + path, {
    method,
    headers: data ? { "Content-Type": "application/json" } : {},
    credentials: "same-origin",
    body: data ? JSON.stringify(data) : undefined,
  });
  if (r.status === 204) return null;
  let j = {};
  try {
    j = await r.json();
  } catch {}
  if (!r.ok) {
    const fieldMsg = j.errors && Object.values(j.errors)[0];
    throw Object.assign(
        new Error(fieldMsg || j.message || j.error || "Ошибка сервера"),
        {
          status: r.status,
          code: j.code,
          errors: j.errors,
        },
    );
  }
  return j;
}
export const demoAccount = {
  name: "Демо-профиль",
  login: "demo",
  email: "",
  emailOn: false,
  telegram: "",
  telegramOn: false,
  whatsapp: "",
  whatsappOn: false,
  days: 3,
  onboarded: true,
};

export function scheduled(s, start, end) {
  const anchor = day(s.firstDue);
  const rows = [];
  let n = Math.max(
      0,
      Math.floor(
          ((start.getFullYear() - anchor.getFullYear()) * 12 +
              start.getMonth() -
              anchor.getMonth()) /
          s.months,
      ),
  );
  for (
      let d = atMonth(anchor, n * s.months);
      d <= end;
      d = atMonth(anchor, ++n * s.months)
  ) {
    if (d >= start)
      rows.push({ key: s.id + "@" + iso(d), date: iso(d), amount: s.amount });
  }
  return rows;
}
export function archiveDemo(s) {
  const kept = read("demo-charges", []);
  const seen = new Set(kept.map((r) => r.key));
  stash("demo-charges", [
    ...kept,
    ...scheduled(s, day(s.started), today()).filter((r) => !seen.has(r.key)),
  ]);
}
export function demoYear(subs, year) {
  const start = day(year + "-01-01"),
      end = day(year + "-12-31"),
      rows = new Map();
  subs
      .flatMap((s) => scheduled(s, start, end))
      .forEach((r) => rows.set(r.key, r));
  read("demo-charges", [])
      .filter((r) => r.date.startsWith(year + "-"))
      .forEach((r) => rows.set(r.key, r));
  const sums = Array(12).fill(0);
  for (const r of rows.values()) sums[day(r.date).getMonth()] += r.amount;
  return sums;
}