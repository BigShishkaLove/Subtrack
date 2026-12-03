import React, { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  LayoutDashboard,
  ChartColumnIncreasing,
  Settings2,
  PanelLeft,
  ChevronRight,
  Sun,
  Moon,
  CalendarDays,
  Plus,
  Menu,
  X,
  BookOpen,
  UserRound,
  ChevronsUpDown,
  LogOut,
  Check,
  Layers,
  ChevronLeft,
  Compass,
} from "lucide-react";
import { KPIs, Chart, Upcoming, Table, Analysis, Modal, Logo } from "./widgets";
import { SubscriptionModal, Settings, Auth } from "./forms";
import {
  api,
  sample,
  archiveDemo,
  read,
  stash,
  demoAccount,
  today,
} from "./model";
import "./style.css";
const pages = [
  ["overview", "Обзор", LayoutDashboard],
  ["analytics", "Аналитика", ChartColumnIncreasing],
  ["settings", "Настройки", Settings2],
];
const copy = {
  overview: [
    "Обзор подписок",
    "Ваши расходы и ближайшие платежи в одном месте.",
  ],
  analytics: [
    "Аналитика",
    "Сравнивайте стоимость подписок и расходы по категориям.",
  ],
  settings: ["Настройки", "Управляйте профилем, темой и напоминаниями."],
};
const route = () =>
  pages.some((p) => p[0] === location.hash.slice(1))
    ? location.hash.slice(1)
    : "overview";
function App() {
  const [page, P] = useState(route),
    [catalog, C] = useState([]),
    [subs, S] = useState([]),
    [account, A] = useState(null),
    [demo, D] = useState(read("demo-profile", demoAccount)),
    [server, V] = useState(false),
    [channels, H] = useState({}),
    [ready, R] = useState(false),
    [error, E] = useState(""),
    [theme, T] = useState(read("theme", "light")),
    [drawer, N] = useState(false),
    [modal, M] = useState(null),
    [guide, G] = useState(null),
    [notice, F] = useState("");
  const profile = account || demo;
  useEffect(() => {
    const on = () => {
      P(route());
      N(false);
    };
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, []);
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    stash("theme", theme);
  }, [theme]);
  useEffect(() => {
    if (!notice) return;
    const t = setTimeout(() => F(""), 3200);
    return () => clearTimeout(t);
  }, [notice]);
  useEffect(() => {
    init();
  }, []);
  async function init() {
    try {
      E("");
      let online = !import.meta.env.VITE_STATIC_DEMO,
        health;
      if (online) {
        health = await api("health");
        if (!health.ok) throw new Error("Сервер недоступен");
        H(health);
      }
      V(online);
      const cat = online
        ? await api("catalog")
        : await (await fetch("/catalog.json")).json();
      C(cat);
      let me = null;
      if (online) {
        try {
          me = await api("me");
        } catch (e) {
          if (e.status !== 401) throw e;
        }
      }
      if (me) {
        A(me);
        S(await api("subscriptions"));
        if (!me.onboarded) startGuide();
      } else {
        S(read("demo-items", sample(cat)));
        if (online && !sessionStorage.getItem("subtrack.visited")) {
          M({ type: "auth" });
          sessionStorage.setItem("subtrack.visited", "1");
        }
      }
      R(true);
    } catch (e) {
      E(
        "Не удалось загрузить данные. Проверьте соединение и повторите попытку.",
      );
    }
  }
  function nav(key) {
    P(key);
    location.hash = key;
    N(false);
    window.scrollTo(0, 0);
  }
  function startGuide() {
    M(null);
    G(0);
    nav("overview");
  }
  async function finishGuide() {
    if (account && !account.onboarded) {
      try {
        A(await api("me", "PUT", { ...account, onboarded: true }));
      } catch (e) {
        F(e.message);
        return;
      }
    }
    G(null);
    nav("overview");
  }
  async function signedIn(a) {
    const items = await api("subscriptions");
    S(items);
    A(a);
    M(null);
    nav("overview");
    if (!a.onboarded) startGuide();
  }
  async function signOut() {
    try {
      await api("logout", "POST");
      A(null);
      S(read("demo-items", sample(catalog)));
      M(null);
      nav("overview");
      F("Вы вышли из аккаунта");
    } catch (e) {
      F(e.message);
    }
  }
  function storeSubs(next) {
    S(next);
    if (!account) stash("demo-items", next);
  }
  async function save(s) {
    if (!account && s.id) archiveDemo(subs.find((v) => v.id === s.id));
    const saved = account
      ? await api(
          "subscriptions" + (s.id ? "/" + s.id : ""),
          s.id ? "PUT" : "POST",
          s,
        )
      : { ...s, id: s.id || Date.now() };
    storeSubs(
      s.id ? subs.map((v) => (v.id === s.id ? saved : v)) : [...subs, saved],
    );
    F(s.id ? "Изменения сохранены" : "Подписка добавлена");
  }
  async function remove(id) {
    if (!account) archiveDemo(subs.find((v) => v.id === id));
    if (account) await api("subscriptions/" + id, "DELETE");
    storeSubs(subs.filter((s) => s.id !== id));
    F("Подписка удалена");
  }
  async function saveProfile(s) {
    if (account) A(await api("me", "PUT", s));
    else {
      const { newPassword, currentPassword, ...clean } = s;
      D(clean);
      stash("demo-profile", clean);
    }
    F("Настройки сохранены");
  }
  const current = pages.find((p) => p[0] === page) || pages[0];
  const guideTexts = [
    [
      "Добро пожаловать в Subtrack",
      "Начните с кнопки «Добавить подписку». Выберите сервис, укажите сумму и дату ближайшего списания.",
    ],
    [
      "Сравните свои расходы",
      "В аналитике месячные и годовые тарифы приведены к одному периоду. Так проще увидеть самые дорогие сервисы.",
    ],
    [
      "Настройте напоминания",
      "Выберите, за сколько дней предупреждать об оплате, и подключите почту или мессенджер.",
    ],
  ];
  return (
    <div className="shell">
      <a className="skip" href="#content">
        Перейти к содержимому
      </a>
      {drawer && (
        <button
          className="shade"
          aria-label="Закрыть меню"
          onClick={() => N(false)}
        />
      )}
      <aside className={drawer ? "sidebar opened" : "sidebar"}>
        <a className="brand" href="#overview" onClick={() => nav("overview")}>
          <img src="/mark.svg" alt="" />
          Subtrack
        </a>
        <nav aria-label="Основная навигация">
          <div className="nav-caption">Рабочее пространство</div>
          {pages.map(([key, title, I]) => (
            <button
              key={key}
              className={"navitem " + (page === key ? "current" : "")}
              aria-current={page === key ? "page" : undefined}
              onClick={() => nav(key)}
            >
              <I size={19} />
              {title}
            </button>
          ))}
        </nav>
        <div className="side-bottom">
          <button className="guide-link" onClick={startGuide}>
            <BookOpen size={18} />
            Гид по приложению
          </button>
          <button
            className="profile"
            onClick={() => M({ type: account ? "profile" : "auth" })}
          >
            <span className="avatar">
              {account ? (
                account.name.slice(0, 1).toUpperCase()
              ) : (
                <UserRound size={19} />
              )}
            </span>
            <span>
              <b>{profile.name}</b>
              <small>{account ? "Личный аккаунт" : "Деморежим"}</small>
            </span>
            <ChevronsUpDown size={15} />
          </button>
        </div>
      </aside>
      <div className="main-wrap">
        <header className="topbar">
          <div className="bread">
            <button
              className="mobile-menu iconbtn"
              aria-label="Открыть меню"
              onClick={() => N(true)}
            >
              <Menu size={21} />
            </button>
            <PanelLeft className="desktop-ico" size={17} />
            <span>Пространство</span>
            <ChevronRight size={13} />
            <b>{current[1]}</b>
          </div>
          <div className="toptools">
            <span className="today">
              <CalendarDays size={16} />
              {today()
                .toLocaleDateString("ru-RU", {
                  day: "numeric",
                  month: "long",
                  year: "numeric",
                })
                .replace(" г.", "")}
            </span>
            <i />
            <button
              className="iconbtn theme"
              aria-label={
                theme === "light"
                  ? "Включить тёмную тему"
                  : "Включить светлую тему"
              }
              onClick={() => T(theme === "light" ? "dark" : "light")}
            >
              {theme === "light" ? <Sun size={19} /> : <Moon size={19} />}
            </button>
          </div>
        </header>
        <main id="content">
          <div className="page-title">
            <div>
              <h1>{copy[page][0]}</h1>
              <p>{copy[page][1]}</p>
            </div>
            {page !== "settings" && (
              <button
                className="primarybtn"
                disabled={!ready}
                onClick={() => M({ type: "add" })}
              >
                <Plus size={18} />
                Добавить подписку
              </button>
            )}
          </div>
          {!ready ? (
            <section className="panel empty-text" role="status">
              {error || "Загружаем подписки…"}
              {error && (
                <button className="textbtn" onClick={init}>
                  Повторить
                </button>
              )}
            </section>
          ) : page === "overview" ? (
            <>
              <KPIs subs={subs} />
              {account && !subs.length && (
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
                          onClick={() => M({ type: "add", initial: c })}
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
                  onShow={() => M({ type: "dates" })}
                />
              </div>
              <Table
                subs={subs}
                catalog={catalog}
                onAdd={() => M({ type: "add" })}
                onEdit={(s) => M({ type: "edit", s })}
              />
            </>
          ) : page === "analytics" ? (
            <Analysis subs={subs} catalog={catalog} account={account} />
          ) : (
            <Settings
              account={profile}
              server={server}
              channels={channels}
              isDemo={!account}
              onSave={saveProfile}
              onAuth={() => M({ type: "auth" })}
              onGuide={startGuide}
              theme={theme}
              onTheme={T}
            />
          )}
        </main>
      </div>
      {(modal?.type === "add" || modal?.type === "edit") && (
        <SubscriptionModal
          catalog={catalog}
          server={server}
          initial={modal.initial}
          edit={modal.s}
          onSave={save}
          onRemove={remove}
          onClose={() => M(null)}
        />
      )}
      {modal?.type === "dates" && (
        <Modal title="Расписание списаний" onClose={() => M(null)}>
          <Upcoming subs={subs} catalog={catalog} all />
        </Modal>
      )}
      {modal?.type === "auth" && (
        <Auth server={server} onSuccess={signedIn} onClose={() => M(null)} />
      )}
      {modal?.type === "profile" && (
        <Modal title={account.name} onClose={() => M(null)}>
          <p>{account.login}</p>
          <div className="btnrow">
            <button
              className="borderbtn"
              onClick={() => {
                M(null);
                nav("settings");
              }}
            >
              <Settings2 size={16} />
              Настройки
            </button>
            <button className="borderbtn" onClick={signOut}>
              <LogOut size={16} />
              Выйти
            </button>
          </div>
        </Modal>
      )}
      {guide !== null && (
        <div className="tour" role="region" aria-label="Гид по приложению">
          <div className="tour-cap">
            <Compass size={18} />
            <span>Гид по приложению · {guide + 1} из 3</span>
            <button
              aria-label="Закончить гид"
              className="iconbtn"
              onClick={finishGuide}
            >
              <X size={15} />
            </button>
          </div>
          <h2>{guideTexts[guide][0]}</h2>
          <p>{guideTexts[guide][1]}</p>
          <div className="btnrow">
            <button className="textbtn" onClick={finishGuide}>
              Пропустить
            </button>
            <button
              className="primarybtn"
              onClick={() => {
                if (guide === 2) finishGuide();
                else {
                  G(guide + 1);
                  nav(pages[guide + 1][0]);
                }
              }}
            >
              {guide === 2 ? "Начать" : "Далее"}
            </button>
          </div>
        </div>
      )}
      {notice && (
        <div role="status" className="toast">
          <Check size={17} />
          {notice}
        </div>
      )}
    </div>
  );
}
createRoot(document.getElementById("root")).render(<App />);
