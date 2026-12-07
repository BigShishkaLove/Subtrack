import React, { useState } from "react";
import { money } from "../../domain/format.js";
import { atMonth, day, today } from "../../domain/dates.js";
import { monthly } from "../../domain/subscriptions.js";
import Select from "../../ui/Select.jsx";

export function Chart({ subs }) {
  const [range, setRange] = useState(6);
  const months = Array.from({ length: Number(range) }, (_, i) => {
    const d = atMonth(today(), i - range + 1);
    const end = new Date(d.getFullYear(), d.getMonth() + 1, 0, 23, 59);
    return {
      label: d.toLocaleString("ru-RU", { month: "short" }).replace(".", ""),
      val: subs
        .filter((s) => day(s.started) <= end)
        .reduce((a, s) => a + monthly(s), 0),
    };
  });
  const high = Math.max(1, ...months.map((m) => m.val)),
    unit = Math.pow(10, Math.floor(Math.log10(high / 4))),
    step = Math.ceil(high / 4 / unit) * unit,
    top = step * 4;
  return (
    <section className="panel trend">
      <div className="panel-head">
        <h2>Динамика расходов</h2>
        <Select
          aria-label="Период графика"
          value={range}
          onValueChange={(value) => setRange(Number(value))}
        >
          <option value="3">3 месяца</option>
          <option value="6">6 месяцев</option>
          <option value="12">12 месяцев</option>
        </Select>
      </div>
      <div className="chart-legend">
        <i />
        Расходы в месяц
      </div>
      <div className="plot">
        <div className="axis">
          {[4, 3, 2, 1, 0].map((n) => (
            <span key={n}>
              {Math.round(step * n).toLocaleString("ru-RU")} ₽
            </span>
          ))}
        </div>
        <div className="canvas">
          <div className="chart-series" data-months={months.length}>
            <div className="grid-lines">
              {[0, 1, 2, 3, 4].map((i) => (
                <i key={i} />
              ))}
            </div>
            <div className="bars">
              {months.map((m, i) => (
                <div className="bar-col" key={i}>
                  <div
                    className={"bar " + (i === months.length - 1 ? "last" : "")}
                    role="img"
                    tabIndex={0}
                    aria-label={m.label + " " + money(m.val)}
                    style={{ height: Math.max(1, (m.val / top) * 100) + "%" }}
                  >
                    <span className="chart-tip" aria-hidden="true">{money(m.val)}</span>
                  </div>
                  <span
                    className={
                      "x-label " + (i === months.length - 1 ? "current" : "")
                    }
                  >
                    {m.label}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
