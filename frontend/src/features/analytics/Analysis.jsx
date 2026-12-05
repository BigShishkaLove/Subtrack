import React, { useMemo, useState } from "react";
import { summarizeSpending } from "./spending.js";
import { money } from "../../domain/format.js";
import { monthly } from "../../domain/subscriptions.js";
import { Logo } from "../../ui/Logo.jsx";
import { YearCharges } from "./YearCharges.jsx";

export function Analysis({ subs, catalog, account, onPeriodChange }) {
  const [annual, setAnnual] = useState(false),
    factor = annual ? 12 : 1;
  const { sorted, total, cats, stops } = useMemo(() => summarizeSpending(subs), [subs]);
  return (
    <>
      <div className="analysis-switch">
        <div className="seg" data-guide="period">
          <button className={!annual ? "active" : ""} aria-pressed={!annual} onClick={() => { setAnnual(false); onPeriodChange?.(null); }}>
            Месяц
          </button>
          <button className={annual ? "active" : ""} aria-pressed={annual} onClick={() => { setAnnual(true); onPeriodChange?.(total * 12); }}>
            Год
          </button>
        </div>
      </div>
      <div className="analysis-grid">
        <div className="analysis-summary">
          <section className="panel category-panel">
            <div className="panel-head">
              <h2>Расходы по категориям</h2>
            </div>
            <div className="donut-wrap">
              <div
                className="donut"
                style={{
                  background: stops
                    ? "conic-gradient(" + stops + ")"
                    : "var(--border)",
                }}
              >
                <div>
                  <small>{annual ? "За год" : "За месяц"}</small>
                  <b>{money(total * factor)}</b>
                </div>
              </div>
            </div>
            <div className="cat-list">
              {cats.map((c) => (
                <div key={c.name}>
                  <span>
                    <i style={{ background: c.color }} />
                    {c.name}
                  </span>
                  <b>{money(c.val * factor)}</b>
                  <small>{Math.round((c.val / total) * 100)}%</small>
                </div>
              ))}
            </div>
          </section>
          <YearCharges subs={subs} account={account} />
        </div>
        <section className="panel">
          <div className="panel-head">
            <h2>Подписки по стоимости</h2>
          </div>
          {!sorted.length && (
            <p className="empty-text">
              Добавьте первую подписку для сравнения.
            </p>
          )}
          <div className="ranking">
            {sorted.map((s) => (
              <div className="rank-row" key={s.id}>
                <Logo item={s} catalog={catalog} />
                <div>
                  <div className="rank-info">
                    <b>{s.name}</b>
                    <strong>{money(monthly(s) * factor)}</strong>
                  </div>
                  <div className="rank-track">
                    <i
                      style={{
                        width: (monthly(s) / monthly(sorted[0])) * 100 + "%",
                      }}
                    />
                  </div>
                </div>
              </div>
            ))}
          </div>
        </section>
      </div>
    </>
  );
}
