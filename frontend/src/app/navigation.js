import { ChartColumnIncreasing, LayoutDashboard, Settings2 } from "lucide-react";

export const pages = [
  ["overview", "Обзор", LayoutDashboard],
  ["analytics", "Аналитика", ChartColumnIncreasing],
  ["settings", "Настройки", Settings2],
];
export const copy = {
  overview: [
    "Обзор подписок",
    "Ваши расходы и ближайшие платежи в одном месте.",
  ],
  analytics: [
    "Аналитика",
    "Сравнивайте стоимость подписок и расходы по категориям.",
  ],
  settings: ["Настройки", "Управляйте профилем, темой и напоминаниями."],
};
export const route = () =>
  pages.some((p) => p[0] === location.hash.slice(1))
    ? location.hash.slice(1)
    : "overview";
