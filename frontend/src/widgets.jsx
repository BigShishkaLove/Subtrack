import Select from "./Select";
import React, { useEffect, useRef, useState } from "react";
import {
  Layers,
  Wallet,
  CreditCard,
  CalendarRange,
  ArrowDown,
  ArrowUp,
  ChevronsUpDown,
  ChevronLeft,
  ChevronRight,
  Clock3,
  Plus,
  Search,
  SlidersHorizontal,
  MoreHorizontal,
  X,
  Check,
  ChartNoAxesColumn,
  Tag,
  Pencil,
  Trash2,
  ArrowUpRight,
  CalendarDays,
} from "lucide-react";
import {
  money,
  plural,
  nextDue,
  period,
  dateText,
  countdown,
  today,
  atMonth,
  day,
  monthly,
  categories,
  api,
  demoYear,
} from "./model";
export function Logo({ item, catalog, small = false }) {
  const c = catalog.find((c) => c.id === (item.service || item.id)),
    [bad, setBad] = useState(false);
  useEffect(() => setBad(false), [c?.logo]);
  return (
    <span
      className={"svc-logo " + (small ? "small" : "")}
      style={{ "--svc": c?.color || "#436be5" }}
    >
      {c?.logo && !bad ? (
        <img src={c.logo} alt="" onError={() => setBad(true)} />
      ) : (
        item.name.slice(0, 1)
      )}
    </span>
  );
}
export function Modal({ title, onClose, children, wide = false }) {
  const ref = useRef();
  useEffect(() => {
    const d = ref.current,
      el = document.activeElement;
    d.showModal();
    document.body.classList.add("locked");
    return () => {
      d.close();
      document.body.classList.remove("locked");
      el?.focus?.();
    };
  }, []);
  return (
    <dialog
      ref={ref}
      className={wide ? "modal wide" : "modal"}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => {
        if (e.target === ref.current) {
          const r = e.target.getBoundingClientRect();
          if (
            e.clientX < r.left ||
            e.clientX > r.right ||
            e.clientY < r.top ||
            e.clientY > r.bottom
          )
            onClose();
        }
      }}
    >
      <div className="modal-head">
        <h2>{title}</h2>
        <button className="iconbtn" aria-label="Закрыть" onClick={onClose}>
          <X size={19} />
        </button>
      </div>
      {children}
    </dialog>
  );
}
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
    </section>
  );
}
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
const collator = new Intl.Collator("ru", { sensitivity: "base" });
const columns = [
  { key: "name", title: "Сервис", asc: "Сервис от А до Я", desc: "Сервис от Я до А", compare: (a, b) => collator.compare(a.name, b.name) },
  { key: "category", title: "Категория", asc: "Категория от А до Я", desc: "Категория от Я до А", compare: (a, b) => collator.compare(a.category, b.category) },
  { key: "cost", title: "Стоимость", asc: "Сначала дешёвые", desc: "Сначала дорогие", compare: (a, b) => a.amount - b.amount },
  { key: "date", title: "Следующее списание", asc: "Сначала ближайшие", desc: "Сначала поздние", compare: (a, b) => nextDue(a) - nextDue(b) },
];

const pageSize = 6;

export function Table({ subs, catalog, onEdit, onAdd }) {
  const [query, Q] = useState(""),
    [category, C] = useState("Все категории"),
    [filters, F] = useState(false),
    [pg, P] = useState(0),
    [sort, setSort] = useState("date-asc");
  const rows = subs.filter(
    (s) =>
      s.name.toLowerCase().includes(query.toLowerCase()) &&
      (category === "Все категории" || category === s.category),
  );
  const [key, direction] = sort.split("-");
  const column = columns.find((c) => c.key === key);
  if (column) {
    const sign = direction === "asc" ? 1 : -1;
    rows.sort((a, b) => sign * column.compare(a, b));
  } else if (sort === "monthly") {
    rows.sort((a, b) => monthly(b) - monthly(a));
  }
  function changeSort(next) {
    setSort(next);
    P(0);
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
                Q(e.target.value);
                P(0);
              }}
              placeholder="Найти подписку"
            />
          </label>
          <button
            className={"borderbtn " + (filters ? "selected" : "")}
            onClick={() => F(!filters)}
            aria-expanded={filters}
          >
            <SlidersHorizontal size={15} />
            Фильтры
          </button>
        </div>
      </div>
      {filters && (
        <div className="filterbar">
          <Select
            aria-label="Категория"
            value={category}
            onValueChange={(value) => {
              C(value);
              P(0);
            }}
          >
            {["Все категории", ...categories].map((c) => (
              <option key={c}>{c}</option>
            ))}
          </Select>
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
      )}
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
              <tr key={s.id}>
                <td>
                  <div className="service-cell">
                    <Logo item={s} catalog={catalog} />
                    <b title={s.name}>{s.name}</b>
                  </div>
                </td>
                <td>
                  <span className={"chip c" + categories.indexOf(s.category)}>
                    {s.category}
                  </span>
                </td>
                <td>
                  <b>{money(s.amount)}</b>
                  <small>{period(s.months)}</small>
                </td>
                <td>{dateText(nextDue(s), true)}</td>
                <td>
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
            onClick={() => P(page - 1)}
          >
            <ChevronLeft size={17} />
          </button>
          <button
            className="iconbtn"
            aria-label="Следующая страница"
            disabled={start + pageSize >= rows.length}
            onClick={() => P(page + 1)}
          >
            <ChevronRight size={17} />
          </button>
        </div>
      )}
    </section>
  );
}
export function Analysis({ subs, catalog, account, onPeriodChange }) {
  const [annual, A] = useState(false),
    factor = annual ? 12 : 1;
  const sorted = [...subs].sort((a, b) => monthly(b) - monthly(a)),
    total = sorted.reduce((a, s) => a + monthly(s), 0);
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
  const cats = categories
    .map((name, i) => ({
      name,
      color: colors[i],
      val: subs
        .filter((s) => s.category === name)
        .reduce((a, s) => a + monthly(s), 0),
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
  return (
    <>
      <div className="analysis-switch">
        <div className="seg" data-guide="period">
          <button className={!annual ? "active" : ""} aria-pressed={!annual} onClick={() => { A(false); onPeriodChange?.(null); }}>
            Месяц
          </button>
          <button className={annual ? "active" : ""} aria-pressed={annual} onClick={() => { A(true); onPeriodChange?.(total * 12); }}>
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

function YearCharges({ subs, account }) {
  const now = today().getFullYear(),
    [year, Y] = useState(now),
    [amounts, A] = useState(null),
    [error, E] = useState("");
  useEffect(() => {
    let stale = false;
    E("");
    A(null);
    if (!account) {
      A(demoYear(subs, year));
      return;
    }
    api("charges?year=" + year)
      .then((v) => {
        if (!stale) A(v);
      })
      .catch((e) => {
        if (!stale) E(e.message);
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
          onValueChange={(value) => Y(Number(value))}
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