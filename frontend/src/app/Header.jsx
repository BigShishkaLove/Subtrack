import React from "react";
import { BookOpen, Moon, Sun } from "lucide-react";
import { pages } from "./navigation.js";

export function Header({ page, ready, startGuide, theme, onTheme, account, nav, onProfile }) {
  return (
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
          onClick={() => onTheme(theme === "light" ? "dark" : "light")}>
          {theme === "light" ? <Sun size={19} /> : <Moon size={19} />}
        </button>
        <button className="profile" aria-label={"Открыть профиль: " + account.name}
          title={account.name} onClick={onProfile}>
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
  );
}
