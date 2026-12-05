const rubles = new Intl.NumberFormat("ru-RU", { maximumFractionDigits: 2 });
export const money = amount => rubles.format(amount) + " ₽";
export const plural = (n, one, few, many) =>
  n % 10 === 1 && n % 100 !== 11
    ? one
    : n % 10 >= 2 && n % 10 <= 4 && !(n % 100 >= 12 && n % 100 <= 14)
      ? few
      : many;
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
