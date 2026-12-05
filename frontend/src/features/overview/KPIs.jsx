import React from "react";
import { CalendarRange, Layers, Wallet } from "lucide-react";
import { money, plural } from "../../domain/format.js";
import { monthly } from "../../domain/subscriptions.js";

function Rings() {
  return (
    <svg className="rings" viewBox="0 0 250 190" aria-hidden="true">
      {Array.from({ length: 11 }, (_, i) => (
        <ellipse
          key={i}
          cx="209"
          cy="142"
          rx={30 + i * 10}
          ry={41 + i * 10}
          transform="rotate(-32 209 142)"
          fill="none"
          stroke="white"
          opacity={0.29 - i * 0.012}
          strokeWidth="1.25"
        />
      ))}
    </svg>
  );
}
export function KPIs({ subs }) {
  const total = subs.reduce((a, s) => a + monthly(s), 0),
    cats = new Set(subs.map((s) => s.category)).size;
  return (
    <div className="kpis">
      {[
        [Wallet, "Расходы в месяц", money(total), "Среднее по всем подпискам"],
        [
          CalendarRange,
          "Расходы в год",
          money(total * 12),
          "При текущих тарифах",
        ],
        [
          Layers,
          "Активные подписки",
          subs.length,
          cats +
            " " +
            plural(cats, "категория", "категории", "категорий") +
            " расходов",
        ],
      ].map(([I, t, v, h], i) => (
        <article key={t} className={"kpi " + (i === 0 ? "primary" : "")}>
          {i === 0 && <Rings />}
          <div className="kpi-top">
            <span className="kpi-ico">
              <I size={18} />
            </span>
            {t}
          </div>
          <strong>{v}</strong>
          <small>{h}</small>
        </article>
      ))}
    </div>
  );
}
