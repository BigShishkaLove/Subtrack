import { nextDue } from "../../domain/dates.js";
import { monthly } from "../../domain/subscriptions.js";

const collator = new Intl.Collator("ru", { sensitivity: "base" });
export const columns = [
  { key: "name", title: "Сервис", asc: "Сервис от А до Я", desc: "Сервис от Я до А", compare: (a, b) => collator.compare(a.name, b.name) },
  { key: "category", title: "Категория", asc: "Категория от А до Я", desc: "Категория от Я до А", compare: (a, b) => collator.compare(a.category, b.category) },
  { key: "cost", title: "Стоимость", asc: "Сначала дешёвые", desc: "Сначала дорогие", compare: (a, b) => a.amount - b.amount },
  { key: "date", title: "Следующее списание", asc: "Сначала ближайшие", desc: "Сначала поздние", compare: (a, b, dueDates) => dueDates.get(a) - dueDates.get(b) },
];

export function selectRows(subscriptions, query, category, sort, dayStart) {
  const needle = query.toLowerCase();
  const rows = subscriptions.filter(subscription =>
    subscription.name.toLowerCase().includes(needle) &&
    (category === "Все категории" || subscription.category === category)
  );
  const [key, direction] = sort.split("-");
  const column = columns.find(item => item.key === key);
  if (column) {
    const sign = direction === "asc" ? 1 : -1;
    const referenceDate = new Date(dayStart);
    const dueDates = key === "date"
      ? new Map(rows.map(row => [row, nextDue(row, referenceDate).getTime()]))
      : null;
    rows.sort((a, b) => sign * column.compare(a, b, dueDates));
  } else if (sort === "monthly") {
    rows.sort((a, b) => monthly(b) - monthly(a));
  }
  return rows;
}
