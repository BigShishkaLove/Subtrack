import React, { useEffect, useState } from "react";
import { money } from "../../domain/format.js";
import { day, today } from "../../domain/dates.js";
import { api } from "../../services/api.js";
import Select from "../../ui/Select.jsx";

export function YearCharges({ subs, account }) {
  const now = today().getFullYear(),
    [year, setYear] = useState(now),
    [amounts, setAmounts] = useState(null),
    [error, setError] = useState("");
  useEffect(() => {
    let stale = false;
    setError("");
    setAmounts(null);
    api("charges?year=" + year)
      .then((v) => {
        if (!stale) setAmounts(v);
      })
      .catch((e) => {
        if (!stale) setError(e.message);
      });
    return () => {
      stale = true;
    };
  }, [account, subs, year]);
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Списания по месяцам</h2>
        <Select
          aria-label="Год списаний"
          value={year}
          onValueChange={(value) => setYear(Number(value))}
        >
          {Array.from(
            {
              length: Math.max(
                7,
                Math.min(
                  301,
                  now -
                    Math.min(
                      now,
                      ...subs.map((s) => day(s.started).getFullYear()),
                    ) +
                    3,
                ),
              ),
            },
            (_, i) => now + 1 - i,
          ).map((y) => (
            <option key={y}>{y}</option>
          ))}
        </Select>
      </div>
      <p className="year-note">
        Суммы по календарю оплаты. Будущие платежи рассчитаны по текущим
        тарифам.
      </p>
      {amounts ? (
        <>
          <div className="year-chart">
            {amounts.map((v, i) => (
              <div key={i}>
                <span>{money(v)}</span>
                <i
                  style={{
                    height:
                      Math.max(1, (v / Math.max(1, ...amounts)) * 94) + "px",
                  }}
                />
                <small>
                  {new Date(year, i, 1)
                    .toLocaleString("ru-RU", { month: "short" })
                    .replace(".", "")}
                </small>
              </div>
            ))}
          </div>
          <div className="year-total">
            Итого за {year} год{" "}
            <b>{money(amounts.reduce((p, n) => p + n, 0))}</b>
          </div>
        </>
      ) : (
        <p>{error || "Загружаем платежи…"}</p>
      )}
    </section>
  );
}
