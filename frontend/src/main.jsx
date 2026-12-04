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
  LogOut,
  Check,
} from "lucide-react";
import { KPIs, Chart, Upcoming, Table, Analysis, Modal, Logo } from "./widgets";
import { SubscriptionModal, Settings, Auth } from "./forms";
import { api, read, stash, today, hosted } from "./model";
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
  const [session, setSession] = useState(undefined);
  const [attempt, retry] = useState(0);
  const [error, setError] = useState("");
  useEffect(() => {
    document.documentElement.dataset.theme = read("theme", "light");
    let active = true;
    const lock = () => {
      active = false;
      setSession(null);
      setError("");
    };
    const recheck = () => {
      active = false;
      setSession(undefined);
      retry(n => n + 1);
    };
    const onStorage = e => { if (e.key === "subtrack.session-change") recheck(); };
    const onRestore = e => { if (e.persisted) recheck(); };
    window.addEventListener("subtrack:expired", lock);
    window.addEventListener("storage", onStorage);
    window.addEventListener("pageshow", onRestore);
    setError("");
    api("me").then(user => {
      if (active) setSession({ user, firstVisit: !!user.firstVisit });
    }).catch(e => {
      if (!active) return;
      if (e.status === 401) setSession(null);
      else setError("Не удалось проверить вход. Проверьте соединение и попробуйте снова.");
    });
    return () => {
      active = false;
      window.removeEventListener("subtrack:expired", lock);
      window.removeEventListener("storage", onStorage);
      window.removeEventListener("pageshow", onRestore);
    };
  }, [attempt]);
  function signedIn(user, action) {
    setSession({ user, firstVisit: action === "register" });
    localStorage.setItem("subtrack.session-change", String(Date.now()));
  }
  async function signOut() {
    if (hosted) {
      window.location.assign("/signout-with-chatgpt?return_to=%2F");
      return;
    }
    await api("logout", "POST");
    setSession(null);
    localStorage.setItem("subtrack.session-change", String(Date.now()));
  }
  if (!session) return <Auth checking={session === undefined} error={error}
    onRetry={() => retry(n => n + 1)} onSuccess={signedIn} />;
  return <Workspace key={session.user.login} initial={session} onSignOut={signOut} />;
}

function Workspace({ initial, onSignOut }) {
  const [page, P] = useState(initial.firstVisit ? "overview" : route),
    [catalog, C] = useState([]),
    [subs, S] = useState([]),
    [account, A] = useState(initial.user),
    [channels, H] = useState({}),
    [ready, R] = useState(false),
    [error, E] = useState(""),
    [theme, T] = useState(read("theme", "light")),
    [modal, M] = useState(null),
    [guide, G] = useState(initial.firstVisit ? 0 : null),
    [practiceTotal, setPracticeTotal] = useState(null),
    [notice, F] = useState("");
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
    if (initial.firstVisit) nav("overview");
    init();
  }, []);
  async function init() {
    E("");
    try {
      const [health, services, items] = await Promise.all([
        api("health"), api("catalog"), api("subscriptions"),
      ]);
      H(health);
      C(services);
      S(items);
      R(true);
    } catch {
      E("Не удалось загрузить данные. Проверьте соединение и повторите попытку.");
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
    if (!account.onboarded) {
      try {
        A(await api("me", "PUT", { ...account, onboarded: true }));
      } catch (e) {
        F(e.message);
        return;
      }
    }
  }
  async function signOut() {
    try {
      await onSignOut();
    } catch (e) {
      F(e.message);
    }
  }
  async function save(s) {
    const saved = await api("subscriptions" + (s.id ? "/" + s.id : ""),
      s.id ? "PUT" : "POST", s);
    S(items => s.id ? items.map(v => v.id === s.id ? saved : v) : [...items, saved]);
    F(s.id ? "Изменения сохранены" : "Подписка добавлена");
  }
  async function remove(id) {
    await api("subscriptions/" + id, "DELETE");
    S(items => items.filter(s => s.id !== id));
    F("Подписка удалена");
  }
  async function saveProfile(s) {
    A(await api("me", "PUT", s));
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
          <button className="profile" aria-label={"Открыть профиль: " + account.name}
            title={account.name} onClick={() => M({ type: "profile" })}>
            <span className="avatar" aria-hidden="true">
              {account.name.slice(0, 1).toUpperCase()}
            </span>
            <span className="profile-text">
              <b>{account.name}</b>
              <small>Личный аккаунт</small>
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
            account={account}
            channels={channels}
            onSave={saveProfile}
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