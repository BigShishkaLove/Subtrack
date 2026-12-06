import React, { useState } from "react";
import { Bell, BookOpen, Mail, MessageCircle, Send, UserRound } from "lucide-react";
import { api, hosted } from "../../services/api.js";
import Select from "../../ui/Select.jsx";
import { Modal } from "../../ui/Modal.jsx";
import { VerificationForm } from "../auth/VerificationForm.jsx";
import { SettingsInput, SettingsWarning } from "./SettingsInput.jsx";
import { TelegramConnect } from "./TelegramConnect.jsx";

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
   onAccount,
   onNotice,
   onGuide,
   guiding,
   theme,
   onTheme,
 }) {
  const [edits, setEdits] = useState({}),
      [err, setErr] = useState(""),
      [warningField, setWarningField] = useState(null),
      [lastSection, setLastSection] = useState("profile"),
      [emailChallenge, setEmailChallenge] = useState(null),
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

  function telegramLinked(me) {
    onAccount(me);
    setEdits(({ telegramOn, ...rest }) => rest);
    setWarningField(null);
    onNotice?.("Telegram подключён");
  }

  function telegramUnlinked() {
    onAccount({ ...account, telegramLinked: false, telegramOn: false });
    setEdits(({ telegramOn, ...rest }) => rest);
    onNotice?.("Telegram отключён");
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
      const nextEmail = String(s.email || "").trim();
      const emailChanged = nextEmail !== account.email;
      const otherChanged = changedFields.some(([field]) => field !== "email");
      if (otherChanged) {
        await onSave({ ...s, email: account.email });
      }
      if (emailChanged) {
        const ch = await api("me/email", "POST", { email: nextEmail });
        setEmailChallenge(ch);
        setEdits((draft) => ({ email: draft.email }));
      } else {
        setEdits({});
      }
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
      <>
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

              <div className="channel">
                <label className="channel-title">
                  <Mail size={18} />
                  <b>Электронная почта</b>
                  <input
                      type="checkbox"
                      className="switch-input sr"
                      role="switch"
                      checked={s.emailOn}
                      onChange={(e) => set("emailOn", e.target.checked)}
                  />
                  <span aria-hidden="true" className="switch-track" />
                </label>
                {s.emailOn && (
                    <label>
                      <span className="sr">mail@example.com</span>
                      <SettingsInput
                          name="email"
                          warningField={warningField}
                          aria-label="mail@example.com"
                          placeholder="mail@example.com"
                          type="email"
                          value={s.email}
                          required
                          onChange={(e) => set("email", e.target.value)}
                      />
                      {s.email.trim() !== account.email && (
                          <small>При сохранении отправим код подтверждения на новый адрес.</small>
                      )}
                      {!channels?.email && (
                          <small>Для отправки подключите канал в конфигурации сервера.</small>
                      )}
                    </label>
                )}
              </div>

              <div className="channel">
                <label className="channel-title">
                  <Send size={18} />
                  <b>Telegram</b>
                  {account.telegramLinked && (
                      <>
                        <input
                            type="checkbox"
                            className="switch-input sr"
                            role="switch"
                            checked={s.telegramOn}
                            onChange={(e) => set("telegramOn", e.target.checked)}
                        />
                        <span aria-hidden="true" className="switch-track" />
                      </>
                  )}
                </label>
                {channels?.telegram ? (
                    <TelegramConnect
                        account={account}
                        onLinked={telegramLinked}
                        onUnlinked={telegramUnlinked}
                    />
                ) : (
                    <small>Для отправки подключите бота в конфигурации сервера.</small>
                )}
              </div>

              <div className="channel">
                <label className="channel-title">
                  <MessageCircle size={18} />
                  <b>WhatsApp</b>
                  <input
                      type="checkbox"
                      className="switch-input sr"
                      role="switch"
                      checked={s.whatsappOn}
                      onChange={(e) => set("whatsappOn", e.target.checked)}
                  />
                  <span aria-hidden="true" className="switch-track" />
                </label>
                {s.whatsappOn && (
                    <label>
                      <span className="sr">Номер с кодом страны</span>
                      <SettingsInput
                          name="whatsapp"
                          warningField={warningField}
                          aria-label="Номер с кодом страны"
                          placeholder="Номер с кодом страны"
                          type="text"
                          pattern="[+]?[0-9]{7,15}"
                          value={s.whatsapp}
                          required
                          onChange={(e) => set("whatsapp", e.target.value)}
                      />
                      {!channels?.whatsapp && (
                          <small>Для отправки подключите канал в конфигурации сервера.</small>
                      )}
                    </label>
                )}
              </div>
            </div>
            {actionSection === "reminders" && saveAction}
          </section>
        </form>

        {emailChallenge && (
            <Modal title="Подтверждение почты" onClose={() => setEmailChallenge(null)}>
              <VerificationForm
                  initialChallenge={emailChallenge}
                  verifyPath="me/email/confirm"
                  resendPath="me/email/resend"
                  submitLabel="Подтвердить почту"
                  backLabel="Отмена"
                  onBack={() => setEmailChallenge(null)}
                  onSuccess={(updated) => {
                    onAccount(updated);
                    setEmailChallenge(null);
                    setEdits(({ email, ...rest }) => rest);
                    onNotice?.("Почта подтверждена и обновлена");
                  }}
              />
            </Modal>
        )}
      </>
  );
}