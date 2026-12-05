import React from "react";
import { Logo } from "../../ui/Logo.jsx";
import { KPIs } from "./KPIs.jsx";
import { Chart } from "./Chart.jsx";
import { Upcoming } from "./Upcoming.jsx";
import { SubscriptionTable } from "./SubscriptionTable.jsx";

export function Overview({ subs, catalog, onAdd, onEdit, onDates }) {
  return (
    <>
      <KPIs subs={subs} />
      {!subs.length && (
        <section className="panel first">
          <h2>Добавьте первую подписку</h2>
          <p>Выберите популярный сервис или укажите свой.</p>
          <div>
            {["spotify", "netflix", "youtube", "yandex-plus"]
              .map((id) => catalog.find((c) => c.id === id))
              .filter(Boolean)
              .map((c) => (
                <button
                  className="borderbtn"
                  key={c.id}
                  onClick={() => onAdd(c)}
                >
                  <Logo item={c} catalog={catalog} small />
                  {c.name}
                </button>
              ))}
          </div>
        </section>
      )}
      <div className="overview-grid">
        <Chart subs={subs} />
        <Upcoming
          subs={subs}
          catalog={catalog}
          onShow={onDates}
        />
      </div>
      <SubscriptionTable
        subs={subs}
        catalog={catalog}
        onAdd={() => onAdd()}
        onEdit={onEdit}
      />
    </>
  );
}
