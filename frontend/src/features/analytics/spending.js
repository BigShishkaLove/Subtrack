import { categories, monthly } from "../../domain/subscriptions.js";

const colors = [
  "#315cf2",
  "#83a4ff",
  "#43b2ad",
  "#e8a85e",
  "#9e89e4",
  "#5a81bc",
  "#ef90ab",
  "#99b667",
];

export function summarizeSpending(subs) {
  const sorted = [...subs].sort((a, b) => monthly(b) - monthly(a)),
    total = sorted.reduce((a, s) => a + monthly(s), 0);
  const totalsByCategory = new Map();
  for (const subscription of subs) {
    const { category } = subscription;
    totalsByCategory.set(category, (totalsByCategory.get(category) ?? 0) + monthly(subscription));
  }
  const cats = categories
    .map((name, i) => ({
      name,
      color: colors[i],
      val: totalsByCategory.get(name) ?? 0,
    }))
    .filter((c) => c.val > 0)
    .sort((a, b) => b.val - a.val);
  let cursor = 0;
  const stops = cats
    .map((c) => {
      const prev = cursor;
      cursor += (c.val / total) * 100;
      return c.color + " " + prev + "% " + cursor + "%";
    })
    .join(",");
  return { sorted, total, cats, stops };
}
