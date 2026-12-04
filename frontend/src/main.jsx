import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  LayoutDashboard,
  ChartColumnIncreasing,
  Settings2,
  Sun,
  Moon,
  CalendarDays,
  Plus,
  BookOpen,
  UserRound,
  LogOut,
  Check,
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
import Guide, { guideSteps } from "./Guide";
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
    [modal, M] = useState(null),
    [guide, G] = useState(null),
    [practiceTotal, setPracticeTotal] = useState(null),
    [notice, F] = useState("");
  const profile = account || demo;
  useEffect(() => {
    const on = () => {
      const next = route();
      P(next);
      G((step) => step !== null && guideSteps[step].page !== next ? null : step);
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
    window.scrollTo(0, 0);
  }
  function showGuideStep(step) {
    setPracticeTotal(null);
    G(step);
    nav(guideSteps[step].page);
  }
  function startGuide() {
    M(null);
    showGuideStep(0);
  }
  async function finishGuide() {
    G(null);
    requestAnimationFrame(() => document.getElementById("guide-launch")?.focus({ preventScroll: true }));
    if (account && !account.onboarded) {
      try {
        A(await api("me", "PUT", { ...account, onboarded: true }));
      } catch (e) {
        F(e.message);
        return;
      }
    }
  }
  async function signedIn(a, action) {
    if (action === "register") {
      A(a);
      S([]);
      startGuide();
      return;
    }
    const items = await api("subscriptions");
    S(items);
    A(a);
    M(null);
    nav("overview");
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
      stash("demo-profile", clean);
      D(clean);
    }
    F("Настройки сохранены");
  }
  return (
    <div className="shell">
      <a className="skip" href="#content" onClick={(event) => {
        event.preventDefault();
        document.getElementById("content").focus();
      }}>
        Перейти к содержимому
      </a>
      <header className="topbar">
        <a className="brand" href="#overview" onClick={() => nav("overview")}>
          <img className="brand-mark" src="/subtrack-mark.png" alt="Subtrack" />
          <span className="brand-word" aria-hidden="true" />
        </a>
        <nav className="page-nav" aria-label="Основная навигация">
          {pages.map(([key, title, Icon]) => (
            <button key={key} className="navitem" onClick={() => nav(key)}
              aria-current={page === key ? "page" : undefined}>
              <Icon size={17} aria-hidden="true" />
              {title}
            </button>
          ))}
        </nav>
        <div className="toptools">
          <button id="guide-launch" disabled={!ready} className="iconbtn" aria-label="Гид по приложению" title="Гид по приложению" onClick={startGuide}>
            <BookOpen size={19} />
          </button>
          <button className="iconbtn theme"
            aria-label={theme === "light" ? "Включить тёмную тему" : "Включить светлую тему"}
            title={theme === "light" ? "Включить тёмную тему" : "Включить светлую тему"}
            onClick={() => T(theme === "light" ? "dark" : "light")}>
            {theme === "light" ? <Sun size={19} /> : <Moon size={19} />}
          </button>
          <button className="profile" aria-label={"Открыть профиль: " + profile.name}
            title={profile.name} onClick={() => M({ type: account ? "profile" : "auth" })}>
            <span className="avatar" aria-hidden="true">
              {account ? account.name.slice(0, 1).toUpperCase() : <UserRound size={19} />}
            </span>
            <span className="profile-text">
              <b>{profile.name}</b>
              <small>{account ? "Личный аккаунт" : "Деморежим"}</small>
            </span>
          </button>
        </div>
      </header>
      <main id="content" tabIndex={-1}>
        <div className="page-title">
          <div>
            <span className="today">
              <CalendarDays size={15} aria-hidden="true" />
              {today().toLocaleDateString("ru-RU", { day: "numeric", month: "long", year: "numeric" }).replace(" г.", "")}
            </span>
            <h1>{copy[page][0]}</h1>
            <p>{copy[page][1]}</p>
          </div>
          {page === "overview" && (
            <button
              className="primarybtn"
              data-guide="add"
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
          <Analysis subs={subs} catalog={catalog} account={account} onPeriodChange={guideSteps[guide]?.target === "period" ? setPracticeTotal : undefined} />
        ) : (
          <Settings
            account={profile}
            server={server}
            channels={channels}
            isDemo={!account}
            onSave={saveProfile}
            onAuth={() => M({ type: "auth" })}
            onGuide={startGuide}
            guiding={guideSteps[guide]?.target === "days"}
            theme={theme}
            onTheme={T}
          />
        )}
      </main>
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
      {guide !== null && ready && !modal && page === guideSteps[guide].page && (
        <Guide key={guide} step={guide} hasSubs={subs.length > 0}
          annual={practiceTotal !== null} annualTotal={practiceTotal}
          onStep={showGuideStep} onClose={finishGuide} />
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