import React, { useEffect, useState } from "react";
import { CalendarDays, Check, LogOut, Plus, Settings2 } from "lucide-react";
import { today } from "../domain/dates.js";
import { read, stash } from "../services/preferences.js";
import { api } from "../services/api.js";
import { Modal } from "../ui/Modal.jsx";
import { Upcoming } from "../features/overview/Upcoming.jsx";
import { Analysis } from "../features/analytics/Analysis.jsx";
import { SubscriptionModal } from "../features/subscriptions/SubscriptionModal.jsx";
import { Settings } from "../features/settings/Settings.jsx";
import { guideSteps } from "../features/guide/steps.js";
import Guide from "../features/guide/Guide.jsx";
import { copy, route } from "./navigation.js";
import { Header } from "./Header.jsx";
import { Overview } from "../features/overview/Overview.jsx";
import { useWorkspaceData } from "./useWorkspaceData.js";

export function Workspace({ initial, onSignOut }) {
  const [page, setPage] = useState(initial.firstVisit ? "overview" : route),
    [theme, setTheme] = useState(() => read("theme", "light")),
    [modal, setModal] = useState(null),
    [guide, setGuide] = useState(initial.firstVisit ? 0 : null),
    [practiceTotal, setPracticeTotal] = useState(null),
    [notice, setNotice] = useState("");
  const { catalog, subs, account, channels, ready, error, init, save, remove, saveProfile, setAccount } = useWorkspaceData(initial.user, setNotice);
  useEffect(() => {
    const on = () => {
      const next = route();
      setPage(next);
      setGuide((step) => step !== null && guideSteps[step].page !== next ? null : step);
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
    const t = setTimeout(() => setNotice(""), 3200);
    return () => clearTimeout(t);
  }, [notice]);
  useEffect(() => {
    if (initial.firstVisit) nav("overview");
  }, []);
  function nav(key) {
    setPage(key);
    location.hash = key;
    window.scrollTo(0, 0);
  }
  function showGuideStep(step) {
    setPracticeTotal(null);
    setGuide(step);
    nav(guideSteps[step].page);
  }
  function startGuide() {
    setModal(null);
    showGuideStep(0);
  }
  async function finishGuide() {
    setGuide(null);
    requestAnimationFrame(() => document.getElementById("guide-launch")?.focus({ preventScroll: true }));
    if (!account.onboarded) {
      try {
        setAccount(await api("me", "PUT", { ...account, onboarded: true }));
      } catch (e) {
        setNotice(e.message);
        return;
      }
    }
  }
  async function signOut() {
    try {
      await onSignOut();
    } catch (e) {
      setNotice(e.message);
    }
  }
  return (
    <div className="shell">
      <a className="skip" href="#content" onClick={(event) => {
        event.preventDefault();
        document.getElementById("content").focus();
      }}>
        Перейти к содержимому
      </a>
      <Header page={page} ready={ready} startGuide={startGuide} theme={theme} onTheme={setTheme}
        account={account} nav={nav} onProfile={() => setModal({ type: "profile" })} />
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
              onClick={() => setModal({ type: "add" })}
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
          <Overview subs={subs} catalog={catalog} onAdd={initial => setModal({ type: "add", initial })}
            onEdit={s => setModal({ type: "edit", s })} onDates={() => setModal({ type: "dates" })} />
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
            onTheme={setTheme}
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
          onClose={() => setModal(null)}
        />
      )}
      {modal?.type === "dates" && (
        <Modal title="Расписание списаний" onClose={() => setModal(null)}>
          <Upcoming subs={subs} catalog={catalog} all />
        </Modal>
      )}
      {modal?.type === "profile" && (
        <Modal title={account.name} onClose={() => setModal(null)}>
          <p>{account.login}</p>
          <div className="btnrow">
            <button
              className="borderbtn"
              onClick={() => {
                setModal(null);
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
