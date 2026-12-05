import React, { useState } from "react";
import { Bell, BookOpen, Mail, MessageCircle, Send, UserRound } from "lucide-react";
import { hosted } from "../../services/api.js";
import Select from "../../ui/Select.jsx";
import { SettingsInput, SettingsWarning } from "./SettingsInput.jsx";

const profileFields = new Set([
  "name",
  "login",
  "newPassword",
  "currentPassword",
]);
const settingsSection = (field) =>
    profileFields.has(field) ? "profile" : "reminders";

export function Settings({
  account,
  channels,
  onSave,
  onGuide,
  guiding,
  theme,
  onTheme,
}) {
  const [edits, setEdits] = useState({}),
      [err, setErr] = useState(""),
      [warningField, setWarningField] = useState(null),
      [lastSection, setLastSection] = useState("profile"),
      [busy, setBusy] = useState(false);
  const s = { ...account, ...edits };
  const changedFields = Object.entries(edits).filter(([field, value]) => {
    if (field === "currentPassword") return false;
    const saved = account[field] ?? (typeof value === "boolean" ? false : "");
    return value !== saved;
  });
  const changedSections = new Set(
      changedFields.map(([field]) => settingsSection(field)),
  );
  const hasChanges = changedFields.length > 0;
  const actionSection = changedSections.has(lastSection)
      ? lastSection
      : changedSections.values().next().value;
  function set(field, value) {
    setLastSection(settingsSection(field));
    setEdits((draft) => ({ ...draft, [field]: value }));
    setErr("");
    if (field === warningField + "On" && !value) setWarningField(null);
  }
  async function submit(e) {
    e.preventDefault();
    if (!hasChanges || busy) return;
    const invalid = e.currentTarget.querySelector("input:invalid");
    if (invalid) {
      setErr("");
      setWarningField(invalid.name);
      invalid.focus();
      return;
    }
    setWarningField(null);
    setBusy(true);
    setErr("");
    try {
      await onSave(s);
      setEdits({});
    } catch (e) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  }
  const saveAction = (
      <div className="settings-save">
        {err && <SettingsWarning>{err}</SettingsWarning>}
        <button type="submit" disabled={busy} className="primarybtn">
          {busy ? "Сохранение…" : "Сохранить настройки"}
        </button>
      </div>
  );
  return (
      <form
          className="settings form"
          noValidate
          onSubmit={submit}
          onInput={(e) => {
            if (e.target.name === warningField && e.target.validity.valid)
              setWarningField(null);
          }}
      >
        <div className="settings-column">
          <section className="panel" inert={busy}>
            <div className="panel-head">
              <h2>
                <UserRound size={19} />
                Профиль
              </h2>
            </div>
            <div className="settings-content">
              <div className="formgrid">
                <label>
                  Имя
                  <SettingsInput
                      name="name"
                      warningField={warningField}
                      required
                      value={s.name}
                      maxLength={80}
                      onChange={(e) => set("name", e.target.value)}
                  />
                </label>
                <label>
                  Логин
                  <SettingsInput
                      name="login"
                      warningField={warningField}
                      required
                      readOnly={hosted}
                      value={s.login}
                      onChange={(e) => set("login", e.target.value)}
                  />
                </label>
                {!hosted && (
                    <>
                      <label>
                        Текущий пароль
                        <input
                            autoComplete="current-password"
                            type="password"
                            value={s.currentPassword || ""}
                            onChange={(e) => set("currentPassword", e.target.value)}
                        />
                      </label>
                      <label>
                        Новый пароль
                        <SettingsInput
                            name="newPassword"
                            warningField={warningField}
                            autoComplete="new-password"
                            type="password"
                            minLength={8}
                            value={s.newPassword || ""}
                            onChange={(e) => set("newPassword", e.target.value)}
                        />
                      </label>
                    </>
                )}
              </div>
            </div>
            {actionSection === "profile" && saveAction}
          </section>
          <section className="panel">
            <div className="panel-head">
              <h2>Интерфейс</h2>
            </div>
            <div className="settings-content interface">
              <label>
                Тема
                <Select value={theme} aria-label="Тема" onValueChange={onTheme}>
                  <option value="system">Системная</option>
                  <option value="light">Светлая</option>
                  <option value="dark">Тёмная</option>
                </Select>
              </label>
              <button type="button" className="borderbtn" onClick={onGuide}>
                <BookOpen size={16} />
                Пройти гид
              </button>
            </div>
          </section>
        </div>
        <section className="panel" inert={busy}>
          <div className="panel-head">
            <h2>
              <Bell size={19} />
              Напоминания
            </h2>
          </div>
          <div className="settings-content">
            <label>
              За сколько дней до оплаты уведомить
              <SettingsInput
                  name="days"
                  data-guide="days"
                  readOnly={guiding}
                  warningField={warningField}
                  type="number"
                  value={s.days}
                  min="0"
                  max="30"
                  required
                  onChange={(e) =>
                      set("days", e.target.value === "" ? "" : +e.target.value)
                  }
              />
            </label>
            {[
              ["email", "Электронная почта", Mail, "mail@example.com"],
              ["telegram", "Telegram", Send, "Числовой ID чата"],
              ["whatsapp", "WhatsApp", MessageCircle, "Номер с кодом страны"],
            ].map(([key, title, I, placeholder]) => (
                <div className="channel" key={key}>
                  <label className="channel-title">
                    <I size={18} />
                    <b>{title}</b>
                    <input
                        type="checkbox"
                        className="switch-input sr"
                        role="switch"
                        checked={s[key + "On"]}
                        onChange={(e) => set(key + "On", e.target.checked)}
                    />
                    <span aria-hidden="true" className="switch-track" />
                  </label>
                  {s[key + "On"] && (
                      <label>
                        <span className="sr">{placeholder}</span>
                        <SettingsInput
                            name={key}
                            warningField={warningField}
                            aria-label={placeholder}
                            placeholder={placeholder}
                            type={key === "email" ? "email" : "text"}
                            pattern={
                              key === "telegram"
                                  ? "-?[0-9]{1,20}"
                                  : key === "whatsapp"
                                      ? "[+]?[0-9]{7,15}"
                                      : undefined
                            }
                            value={s[key]}
                            required
                            onChange={(e) => set(key, e.target.value)}
                        />
                        {!channels?.[key] && (
                            <small>
                              Для отправки подключите канал в конфигурации сервера.
                            </small>
                        )}
                      </label>
                  )}
                </div>
            ))}
          </div>
          {actionSection === "reminders" && saveAction}
        </section>
      </form>
  );
}
