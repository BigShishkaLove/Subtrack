import React from "react";
import { CalendarDays, ChevronRight, Clock3 } from "lucide-react";
import { dateText, money } from "../../domain/format.js";
import { countdown, nextDue } from "../../domain/dates.js";
import { Logo } from "../../ui/Logo.jsx";

export function Upcoming({ subs, catalog, onShow, all = false }) {
  const sorted = [...subs].sort((a, b) => nextDue(a) - nextDue(b)),
    items = all ? sorted : sorted.slice(0, 3);
  return (
    <section
      className={all ? "upcoming-all" : "panel upcoming"}
      aria-label={all ? "Список предстоящих списаний" : undefined}
      tabIndex={all ? 0 : undefined}
    >
      {!all && (
        <div className="panel-head">
          <h2>Ближайшие списания</h2>
          <span className="muted-icon">
            <Clock3 size={18} />
          </span>
        </div>
      )}
      <div className="due-list">
        {items.map((s) => (
          <div className="due-row" key={s.id}>
            <Logo item={s} catalog={catalog} />
            <div className="due-name">
              <b>{s.name}</b>
              <small>{dateText(nextDue(s), true)}</small>
            </div>
            <div className="due-money">
              <b>{money(s.amount)}</b>
              <small>{countdown(nextDue(s))}</small>
            </div>
          </div>
        ))}
        {!items.length && (
          <p className="empty-text">Здесь появятся даты ваших платежей.</p>
        )}
      </div>
      {!all && (
        <button className="calendar-link" onClick={onShow}>
          <CalendarDays size={15} />
          Все списания <ChevronRight size={15} />
        </button>
      )}
    </section>
  );
}
