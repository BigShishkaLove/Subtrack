import React from "react";
import { Eye, EyeOff } from "lucide-react";

export function CredentialsForm({ register, visible, busy, message, submit, toggleMode, togglePassword }) {
  return (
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
              onClick={togglePassword}
          >
            {visible ? <EyeOff size={18} /> : <Eye size={18} />}
          </button>
        </div>
        {register && (
            <small id="password-hint">Используйте не менее 8 символов.</small>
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
            onClick={toggleMode}
        >
          {register ? "Уже есть аккаунт? Войти" : "Создать аккаунт"}
        </button>
      </form>
    </>
  );
}
