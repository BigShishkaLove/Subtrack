import React, { useEffect, useRef, useState } from "react";
import {
  Search,
  Plus,
  ChevronRight,
  ChevronLeft,
  Trash2,
  Mail,
  Send,
  MessageCircle,
  UserRound,
  Bell,
  Check,
  Eye,
  EyeOff,
  BookOpen,
  CircleAlert,
  RefreshCw,
} from "lucide-react";
import Select from "./Select";
import { Logo, Modal } from "./widgets";
import { api, iso, today, atMonth, categories, period, hosted } from "./model";

const featured = [
  "spotify",
  "netflix",
  "youtube",
  "figma",
  "notion",
  "icloud",
  "yandex-plus",
];

export function CatalogPicker({ catalog, onPick }) {
  const [q, Q] = useState(""),
      [results, R] = useState(null),
      [error, E] = useState("");
  useEffect(() => {
    let stale = false;
    R(null);
    E("");
    if (!q.trim()) return;
    const t = setTimeout(
        () =>
            api("catalog?q=" + encodeURIComponent(q.trim()))
                .then((r) => {
                  if (!stale) R(r);
                })
                .catch((e) => {
                  if (!stale) E(e.message);
                }),
        170,
    );
    return () => {
      stale = true;
      clearTimeout(t);
    };
  }, [q]);
  const items = q.trim()
      ? results
      : [
        ...featured
            .map((id) => catalog.find((c) => c.id === id))
            .filter(Boolean),
        ...catalog.filter((c) => !featured.includes(c.id)),
      ];
  return (
      <>
        <label className="searchbox big">
          <Search size={18} />
          <input
              autoFocus
              placeholder="Поиск среди сервисов"
              aria-label="Поиск по каталогу"
              value={q}
              maxLength={70}
              onChange={(e) => Q(e.target.value)}
          />
        </label>
        <div className="section-caption">
          {q ? "Результаты поиска" : "Популярные сервисы"}
        </div>
        <div className="pick-list">
          {items?.slice(0, 40).map((c) => (
              <button key={c.id} onClick={() => onPick(c)}>
                <Logo item={c} catalog={catalog} />
                <span>
              <b>{c.name}</b>
              <small>{c.category}</small>
            </span>
                <ChevronRight size={16} />
              </button>
          ))}
          {items?.length === 0 && (
              <p className="empty-text">Сервис не найден. Можно добавить свой.</p>
          )}
          {!items && <p>{error || "Поиск…"}</p>}
        </div>
        <button
            className="borderbtn full"
            onClick={() =>
                onPick({
                  id: "",
                  name: q.trim(),
                  category: "Другое",
                  amount: "",
                  months: 1,
                })
            }
        >
          <Plus size={16} />
          Добавить свой сервис
        </button>
      </>
  );
}

export function SubscriptionModal({
                                    edit,
                                    initial,
                                    catalog,
                                    onSave,
                                    onRemove,
                                    onClose,
                                  }) {
  const blank = (c) => ({
    service: c.id,
    name: c.name,
    category: c.category,
    amount: c.amount,
    months: c.months,
    firstDue: iso(atMonth(today(), c.months)),
    started: iso(today()),
  });
  const [s, S] = useState(edit || (initial ? blank(initial) : null)),
      [confirm, C] = useState(false),
      [busy, B] = useState(false),
      [error, E] = useState("");
  function set(k, v) {
    S({ ...s, [k]: v });
  }
  async function submit(e) {
    e?.preventDefault();
    if (busy) return;
    B(true);
    E("");
    try {
      if (confirm) await onRemove(s.id);
      else
        await onSave({
          ...s,
          name: s.name.trim(),
          months: +s.months,
          amount: +s.amount,
        });
      onClose();
    } catch (e) {
      E(e.message);
    } finally {
      B(false);
    }
  }
  return (
      <Modal
          title={
            confirm
                ? "Удалить подписку?"
                : edit
                    ? "Редактировать подписку"
                    : "Добавить подписку"
          }
          onClose={onClose}
      >
        {confirm ? (
            <>
              <p>
                «{s.name}» исчезнет из списка и расчёта расходов. Подписка в самом
                сервисе продолжит действовать.
              </p>
              {error && <p role="alert">{error}</p>}
              <div className="btnrow">
                <button className="borderbtn" onClick={() => C(false)}>
                  Отмена
                </button>
                <button className="dangerbtn" disabled={busy} onClick={submit}>
                  Удалить
                </button>
              </div>
            </>
        ) : !s ? (
            <CatalogPicker catalog={catalog} onPick={(c) => S(blank(c))} />
        ) : (
            <form onSubmit={submit} className="form">
              <div className="selected-service">
                <Logo item={s} catalog={catalog} />
                <div>
                  <b>{s.name || "Свой сервис"}</b>
                  <small>
                    {s.service
                        ? "Укажите условия своего тарифа"
                        : "Введите данные подписки"}
                  </small>
                </div>
                {!edit && (
                    <button type="button" className="textbtn" onClick={() => S(null)}>
                      Выбрать другой
                    </button>
                )}
              </div>
              <label>
                Название
                <input
                    required
                    maxLength={100}
                    value={s.name}
                    onChange={(e) => set("name", e.target.value)}
                />
              </label>
              <label>
                Категория
                <Select
                    value={s.category}
                    aria-label="Категория"
                    onValueChange={(value) => set("category", value)}
                >
                  {categories.map((c) => (
                      <option key={c}>{c}</option>
                  ))}
                </Select>
              </label>
              <div className="formgrid">
                <label>
                  Цена за период, ₽
                  <input
                      type="number"
                      step=".01"
                      min=".01"
                      max="1000000000"
                      required
                      value={s.amount}
                      onChange={(e) => set("amount", e.target.value)}
                  />
                </label>
                <label>
                  Период, месяцев
                  <input
                      type="number"
                      min="1"
                      max="120"
                      required
                      value={s.months}
                      onChange={(e) => set("months", e.target.value)}
                  />
                </label>
                <label>
                  Начало учёта
                  <input
                      type="date"
                      required
                      max={s.firstDue}
                      value={s.started}
                      onChange={(e) => set("started", e.target.value)}
                  />
                </label>
                <label>
                  Дата списания
                  <input
                      type="date"
                      min={s.started}
                      required
                      value={s.firstDue}
                      onChange={(e) => set("firstDue", e.target.value)}
                  />
                </label>
              </div>
              {s.service && !edit && (
                  <small>Цена из каталога ориентировочная. Её можно изменить.</small>
              )}
              {error && (
                  <p className="err" role="alert">
                    {error}
                  </p>
              )}
              <div className="btnrow">
                {edit && (
                    <button
                        type="button"
                        className="textbtn red"
                        onClick={() => C(true)}
                    >
                      <Trash2 size={15} />
                      Удалить
                    </button>
                )}
                <button type="submit" className="primarybtn push" disabled={busy}>
                  {busy ? "Сохранение…" : edit ? "Сохранить" : "Добавить подписку"}
                </button>
              </div>
            </form>
        )}
      </Modal>
  );
}

const emptyDigits = ["", "", "", "", "", ""];

export function Auth({ checking, error, onRetry, onSuccess }) {
  const [register, setRegister] = useState(false);
  const [visible, setVisible] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [info, setInfo] = useState("");
  const [challenge, setChallenge] = useState(null);
  const [digits, setDigits] = useState(emptyDigits);
  const [cooldown, setCooldown] = useState(0);
  const otpRefs = useRef([]);

  useEffect(() => {
    if (cooldown <= 0) return;
    const t = setTimeout(() => setCooldown((c) => Math.max(0, c - 1)), 1000);
    return () => clearTimeout(t);
  }, [cooldown]);

  useEffect(() => {
    if (challenge) otpRefs.current[0]?.focus();
  }, [challenge?.challengeToken]);

  async function submit(event) {
    event.preventDefault();
    if (busy) return;
    const data = Object.fromEntries(new FormData(event.currentTarget));
    setMessage("");
    setInfo("");
    setBusy(true);
    try {
      const action = register ? "register" : "login";
      const res = await api(action, "POST", data);
      if (res?.verificationRequired) {
        setChallenge({ ...res, action });
        setDigits(emptyDigits);
        setCooldown(res.retryAfter ?? 60);
        return;
      }
      onSuccess(res, action);
    } catch (e) {
      setMessage(
          e instanceof TypeError
              ? "Сервер недоступен. Попробуйте ещё раз."
              : e.message,
      );
    } finally {
      setBusy(false);
    }
  }

  async function submitCode(event) {
    event.preventDefault();
    const code = digits.join("");
    if (busy || code.length !== 6) return;
    setMessage("");
    setInfo("");
    setBusy(true);
    try {
      const user = await api("verify-email", "POST", {
        challengeToken: challenge.challengeToken,
        code,
      });
      onSuccess(user, challenge.action);
    } catch (e) {
      setMessage(
          e instanceof TypeError
              ? "Сервер недоступен. Попробуйте ещё раз."
              : e.message,
      );
    } finally {
      setBusy(false);
    }
  }

  async function resendCode() {
    if (busy || cooldown > 0) return;
    setMessage("");
    setInfo("");
    setBusy(true);
    try {
      const res = await api("resend-code", "POST", {
        challengeToken: challenge.challengeToken,
      });
      setChallenge((prev) => ({ ...prev, ...res }));
      setCooldown(res.retryAfter ?? 60);
      setDigits(emptyDigits);
      setInfo("Новый код отправлен на почту");
    } catch (e) {
      setMessage(
          e instanceof TypeError
              ? "Сервер недоступен. Попробуйте ещё раз."
              : e.message,
      );
    } finally {
      setBusy(false);
    }
  }

  function handleDigitChange(index, raw) {
    const clean = raw.replace(/\D/g, "");
    setMessage("");
    setInfo("");
    if (!clean) {
      const next = [...digits];
      next[index] = "";
      setDigits(next);
      return;
    }
    const next = [...digits];
    const chars = clean.slice(0, 6 - index).split("");
    chars.forEach((ch, offset) => {
      next[index + offset] = ch;
    });
    setDigits(next);
    otpRefs.current[Math.min(5, index + chars.length)]?.focus();
  }

  function handleDigitKey(index, event) {
    if (event.key === "Backspace" && !digits[index] && index > 0) {
      event.preventDefault();
      const next = [...digits];
      next[index - 1] = "";
      setDigits(next);
      otpRefs.current[index - 1]?.focus();
    } else if (event.key === "ArrowLeft" && index > 0) {
      event.preventDefault();
      otpRefs.current[index - 1]?.focus();
    } else if (event.key === "ArrowRight" && index < 5) {
      event.preventDefault();
      otpRefs.current[index + 1]?.focus();
    }
  }

  function handlePaste(event) {
    const pasted = event.clipboardData
        .getData("text")
        .replace(/\D/g, "")
        .slice(0, 6);
    if (!pasted) return;
    event.preventDefault();
    const next = [...emptyDigits];
    pasted.split("").forEach((ch, i) => {
      next[i] = ch;
    });
    setDigits(next);
    setMessage("");
    setInfo("");
    otpRefs.current[Math.min(5, pasted.length - 1)]?.focus();
  }

  function leaveChallenge() {
    setChallenge(null);
    setDigits(emptyDigits);
    setMessage("");
    setInfo("");
  }

  return (
      <main className="auth-page">
        <section className="auth-card" aria-labelledby="auth-title">
          <div className="brand auth-brand">
            <img className="brand-mark" src="/subtrack-mark.png" alt="Subtrack" />
            <span className="brand-word" aria-hidden="true" />
          </div>
          <h1 id="auth-title">
            {challenge
                ? "Подтверждение почты"
                : register
                    ? "Создать аккаунт"
                    : "Войти в Subtrack"}
          </h1>
          {checking ? (
              <div className="auth-state">
                <p role="status">{error || "Проверяем вход…"}</p>
                {error && (
                    <button className="borderbtn" onClick={onRetry}>
                      Повторить
                    </button>
                )}
              </div>
          ) : hosted ? (
              <>
                <p>Войдите, чтобы открыть свои подписки и ближайшие списания.</p>
                <a
                    className="primarybtn full"
                    href="/signin-with-chatgpt?return_to=%2F"
                    target="_top"
                >
                  Войти через ChatGPT
                </a>
              </>
          ) : challenge ? (
              <>
                <div className="selected-service verify-banner">
              <span className="verify-badge" aria-hidden="true">
                <Mail size={18} />
              </span>
                  <div>
                    <b>Код отправлен на {challenge.email}</b>
                    <small>Введите 6 цифр из письма</small>
                  </div>
                  <button
                      type="button"
                      className="textbtn"
                      disabled={busy}
                      onClick={leaveChallenge}
                  >
                    Изменить
                  </button>
                </div>
                <form key="verify" className="form" onSubmit={submitCode}>
                  <fieldset className="otp-group">
                    <legend className="sr">Код подтверждения из 6 цифр</legend>
                    <div className="otp-grid" onPaste={handlePaste}>
                      {digits.map((digit, i) => (
                          <input
                              key={i}
                              ref={(el) => (otpRefs.current[i] = el)}
                              className="otp-box"
                              type="text"
                              inputMode="numeric"
                              autoComplete={i === 0 ? "one-time-code" : "off"}
                              maxLength={6}
                              aria-label={"Цифра " + (i + 1) + " из 6"}
                              aria-invalid={message ? true : undefined}
                              value={digit}
                              onChange={(e) => handleDigitChange(i, e.target.value)}
                              onKeyDown={(e) => handleDigitKey(i, e)}
                          />
                      ))}
                    </div>
                  </fieldset>
                  {info && (
                      <p className="verify-info" role="status">
                        <Check size={15} aria-hidden="true" />
                        {info}
                      </p>
                  )}
                  {message && (
                      <p className="err" role="alert">
                        {message}
                      </p>
                  )}
                  <button
                      className="primarybtn full"
                      disabled={busy || digits.join("").length < 6}
                  >
                    {busy ? "Проверка…" : "Подтвердить и войти"}
                  </button>
                  <div className="verify-actions">
                    <button
                        type="button"
                        className="textbtn"
                        disabled={busy}
                        onClick={leaveChallenge}
                    >
                      <ChevronLeft size={15} />
                      Назад
                    </button>
                    <button
                        type="button"
                        className="textbtn"
                        disabled={cooldown > 0 || busy}
                        onClick={resendCode}
                    >
                      <RefreshCw size={14} />
                      {cooldown > 0
                          ? `Отправить снова (${cooldown} с)`
                          : "Отправить код снова"}
                    </button>
                  </div>
                </form>
              </>
          ) : (
              <>
                <p>
                  {register
                      ? "Добавьте свои подписки и следите за датами списаний."
                      : "Ваши подписки, расходы и ближайшие списания."}
                </p>
                <form
                    key={register ? "register" : "login"}
                    className="form"
                    onSubmit={submit}
                >
                  {register && (
                      <>
                        <label>
                          Имя
                          <input
                              name="name"
                              autoComplete="name"
                              required
                              maxLength={80}
                          />
                        </label>
                        <label>
                          Электронная почта
                          <input
                              type="email"
                              name="email"
                              autoComplete="email"
                              required
                          />
                        </label>
                      </>
                  )}
                  <label>
                    Логин
                    <input
                        name="login"
                        autoComplete="username"
                        required
                        minLength={3}
                        maxLength={80}
                    />
                  </label>
                  <label htmlFor="auth-password">Пароль</label>
                  <div className="auth-password">
                    <input
                        id="auth-password"
                        type={visible ? "text" : "password"}
                        name="password"
                        autoComplete={register ? "new-password" : "current-password"}
                        required
                        minLength={register ? 8 : 1}
                        aria-describedby={register ? "password-hint" : undefined}
                    />
                    <button
                        type="button"
                        className="iconbtn"
                        aria-label={visible ? "Скрыть пароль" : "Показать пароль"}
                        onClick={() => setVisible(!visible)}
                    >
                      {visible ? <EyeOff size={18} /> : <Eye size={18} />}
                    </button>
                  </div>
                  {register && (
                      <small id="password-hint">От 8 символов, до 72 байт.</small>
                  )}
                  {message && (
                      <p className="err" role="alert">
                        {message}
                      </p>
                  )}
                  <button className="primarybtn full" disabled={busy}>
                    {busy ? "Подождите…" : register ? "Получить код" : "Войти"}
                  </button>
                  <button
                      type="button"
                      className="textbtn center"
                      disabled={busy}
                      onClick={() => {
                        setRegister(!register);
                        setVisible(false);
                        setMessage("");
                      }}
                  >
                    {register ? "Уже есть аккаунт? Войти" : "Создать аккаунт"}
                  </button>
                </form>
              </>
          )}
        </section>
      </main>
  );
}

const settingsHints = {
  name: "Введите имя профиля.",
  login: "Введите логин.",
  newPassword: "Введите не менее 8 символов для нового пароля.",
  days: "Укажите целое число от 0 до 30.",
  email: "Укажите электронную почту, например name@example.com.",
  telegram:
      "Введите ID чата: от 1 до 20 цифр. Перед цифрами возможен минус.",
  whatsapp: "Введите номер с кодом страны: от 7 до 15 цифр, без пробелов.",
};

function SettingsWarning({ id, children }) {
  return (
      <span className="settings-warning" id={id} role="alert">
      <span className="warning-icon" aria-hidden="true">
        <CircleAlert size={17} />
      </span>
      <span>{children}</span>
    </span>
  );
}

function SettingsInput({ name, warningField, ...props }) {
  const invalid = warningField === name;
  const hintId = "settings-hint-" + name;
  return (
      <>
        <input
            {...props}
            name={name}
            aria-invalid={invalid || undefined}
            aria-describedby={invalid ? hintId : undefined}
        />
        {invalid && (
            <SettingsWarning id={hintId}>{settingsHints[name]}</SettingsWarning>
        )}
      </>
  );
}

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
      [err, E] = useState(""),
      [warningField, setWarningField] = useState(null),
      [lastSection, setLastSection] = useState("profile"),
      [busy, B] = useState(false);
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
    E("");
    if (field === warningField + "On" && !value) setWarningField(null);
  }
  async function submit(e) {
    e.preventDefault();
    if (!hasChanges || busy) return;
    const invalid = e.currentTarget.querySelector("input:invalid");
    if (invalid) {
      E("");
      setWarningField(invalid.name);
      invalid.focus();
      return;
    }
    setWarningField(null);
    B(true);
    E("");
    try {
      await onSave(s);
      setEdits({});
    } catch (e) {
      E(e.message);
    } finally {
      B(false);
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