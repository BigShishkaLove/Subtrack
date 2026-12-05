import React, { useState } from "react";
import { api, hosted } from "../../services/api.js";
import { CredentialsForm } from "./CredentialsForm.jsx";
import { VerificationForm } from "./VerificationForm.jsx";
import { authError } from "./authError.js";

export function Auth({ checking, error, onRetry, onSuccess }) {
  const [register, setRegister] = useState(false);
  const [visible, setVisible] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [challenge, setChallenge] = useState(null);
  async function submit(event) {
    event.preventDefault();
    if (busy) return;
    const data = Object.fromEntries(new FormData(event.currentTarget));
    setMessage("");
    setBusy(true);
    try {
      const action = register ? "register" : "login";
      const res = await api(action, "POST", data);
      if (res?.verificationRequired) {
        setChallenge({ ...res, action });
        return;
      }
      onSuccess(res, action);
    } catch (e) {
      setMessage(authError(e));
    } finally {
      setBusy(false);
    }
  }
  function toggleMode() {
    setRegister(!register);
    setVisible(false);
    setMessage("");
  }
  function togglePassword() {
    setVisible(!visible);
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
              <VerificationForm initialChallenge={challenge} onSuccess={onSuccess} onBack={() => setChallenge(null)} />
          ) : (
              <CredentialsForm register={register} visible={visible} busy={busy} message={message} submit={submit} toggleMode={toggleMode} togglePassword={togglePassword} />
          )}
        </section>
      </main>
  );
}
