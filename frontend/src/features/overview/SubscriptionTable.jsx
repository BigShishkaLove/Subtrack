import { columns, selectRows } from "./subscriptionRows.js";
import React, { useMemo, useState } from "react";
import { ArrowDown, ArrowUp, ChevronLeft, ChevronRight, ChevronsUpDown, MoreHorizontal, Search, SlidersHorizontal } from "lucide-react";
import { dateText, money, period } from "../../domain/format.js";
import { nextDue, today } from "../../domain/dates.js";
import { categories } from "../../domain/subscriptions.js";
import Select from "../../ui/Select.jsx";
import { Logo } from "../../ui/Logo.jsx";

const pageSize = 6;

export function SubscriptionTable({ subs, catalog, onEdit, onAdd }) {
  const [query, setQuery] = useState(""),
    [category, setCategory] = useState("Все категории"),
    [filters, setFilters] = useState(false),
    [pg, setPg] = useState(0),
    [sort, setSort] = useState("date-asc");
  const dayStart = today().getTime();
  const rows = useMemo(
    () => selectRows(subs, query, category, sort, dayStart),
    [subs, query, category, sort, dayStart],
  );
  const [key, direction] = sort.split("-");
  function changeSort(next) {
    setSort(next);
    setPg(0);
  }
  const page = Math.min(pg, Math.max(0, Math.ceil(rows.length / pageSize) - 1));
  const start = page * pageSize;
  const pageRows = rows.slice(start, start + pageSize);
  const reservedRows = Math.min(subs.length, pageSize);
  const emptySlots = reservedRows - pageRows.length;
  return (
    <section className="panel table-panel">
      <div className="panel-head table-head">
        <div className="heading-count">
          <h2>Мои подписки</h2>
          <span>{subs.length}</span>
        </div>
        <div className="table-actions">
          <label className="searchbox">
            <Search size={16} />
            <input
              aria-label="Поиск по подпискам"
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setPg(0);
              }}
              placeholder="Найти подписку"
            />
          </label>
          <button
            className={"borderbtn " + (filters ? "selected" : "")}
            onClick={() => setFilters(!filters)}
            aria-expanded={filters}
          >
            <SlidersHorizontal size={15} />
            Фильтры
          </button>
        </div>
      </div>
      <div className={filters ? "filterbar" : "filterbar filterbar-closed"}>
        {filters && (
          <Select
            aria-label="Категория"
            value={category}
            onValueChange={(value) => {
              setCategory(value);
              setPg(0);
            }}
          >
            {["Все категории", ...categories].map((c) => (
              <option key={c}>{c}</option>
            ))}
          </Select>
        )}
        <Select
          aria-label="Сортировка"
          value={sort}
          onValueChange={changeSort}
        >
          <option value="added">По добавлению</option>
          {columns.flatMap((c) => ["asc", "desc"].map((direction) => (
            <option key={c.key + direction} value={c.key + "-" + direction}>{c[direction]}</option>
          )))}
          <option value="monthly">По расходам в месяц ↓</option>
        </Select>
      </div>
      <div className={reservedRows ? "table-scroll stable-rows" : "table-scroll"}>
        <table>
          <thead>
            <tr>
              {columns.map((c) => {
                const active = c.key === key;
                const Icon = active ? (direction === "asc" ? ArrowUp : ArrowDown) : ChevronsUpDown;
                return (
                  <th key={c.key} scope="col" aria-sort={active ? (direction === "asc" ? "ascending" : "descending") : undefined}>
                    <button className="sort-heading" type="button" onClick={() =>
                      changeSort(c.key + (active && direction === "asc" ? "-desc" : "-asc"))
                    }>
                      {c.title}<Icon size={14} aria-hidden="true" />
                    </button>
                  </th>
                );
              })}
              <th scope="col"><span className="sr">Действия</span></th>
            </tr>
          </thead>
          <tbody>
            {pageRows.map((s) => (
              <tr className="subscription-row" key={s.id}>
                <td className="subscription-name">
                  <div className="service-cell">
                    <Logo item={s} catalog={catalog} />
                    <b title={s.name}>{s.name}</b>
                  </div>
                </td>
                <td className="subscription-category">
                  <span className={"chip c" + categories.indexOf(s.category)}>
                    {s.category}
                  </span>
                </td>
                <td className="subscription-cost">
                  <span className="mobile-field-label">Стоимость</span>
                  <b>{money(s.amount)}</b>
                  <small>{period(s.months)}</small>
                </td>
                <td className="subscription-date">
                  <span className="mobile-field-label">Следующее списание</span>
                  {dateText(nextDue(s), true)}
                </td>
                <td className="subscription-edit">
                  <button
                    className="iconbtn"
                    aria-label={"Изменить " + s.name}
                    onClick={() => onEdit(s)}
                  >
                    <MoreHorizontal size={20} />
                  </button>
                </td>
              </tr>
            ))}
            {emptySlots > 0 && (
              <tr className="page-spacer" aria-hidden={rows.length ? true : undefined}>
                <td colSpan={columns.length + 1} style={{ "--empty-rows": emptySlots }}>
                  {!rows.length && <span className="no-matches" role="status">Подписок по этому запросу нет.</span>}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      {!subs.length && (
        <div className="empty-text">
          Добавьте первую подписку, чтобы видеть расходы и даты платежей.
          <button className="textbtn" onClick={onAdd}>Добавить подписку</button>
        </div>
      )}
      {subs.length > pageSize && (
        <div className="pagination">
          <small>{rows.length ? (start + 1) + "–" + (start + pageRows.length) + " из " + rows.length : "Найдено: 0"}</small>
          <button
            className="iconbtn"
            aria-label="Предыдущая страница"
            disabled={!page}
            onClick={() => setPg(page - 1)}
          >
            <ChevronLeft size={17} />
          </button>
          <button
            className="iconbtn"
            aria-label="Следующая страница"
            disabled={start + pageSize >= rows.length}
            onClick={() => setPg(page + 1)}
          >
            <ChevronRight size={17} />
          </button>
        </div>
      )}
    </section>
  );
}
