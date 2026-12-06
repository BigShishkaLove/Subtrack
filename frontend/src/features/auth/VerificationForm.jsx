import React, { useState, useRef, useEffect } from "react";
import { Check, ChevronLeft, Mail, RefreshCw } from "lucide-react";
import { api } from "../../services/api.js";
import { authError } from "./authError.js";

const emptyDigits = Array(6).fill("");

export function VerificationForm({
 initialChallenge,
 onSuccess,
 onBack,
 verifyPath = "verify-email",
 resendPath = "resend-code",
 submitLabel = "Подтвердить и войти",
 backLabel = "Назад",
}) {
  const [challenge, setChallenge] = useState(initialChallenge);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [info, setInfo] = useState("");
  const [digits, setDigits] = useState(emptyDigits);
  const [cooldown, setCooldown] = useState(initialChallenge.retryAfter ?? 60);
  const otpRefs = useRef([]);

  useEffect(() => {
    setChallenge(initialChallenge);
    setDigits(emptyDigits);
    setMessage("");
    setInfo("");
    setCooldown(initialChallenge.retryAfter ?? 60);
  }, [initialChallenge.challengeToken]);

  useEffect(() => {
    if (cooldown <= 0) return;
    const t = setTimeout(() => setCooldown((c) => Math.max(0, c - 1)), 1000);
    return () => clearTimeout(t);
  }, [cooldown]);

  useEffect(() => {
    if (challenge) otpRefs.current[0]?.focus();
  }, [challenge?.challengeToken]);

  async function submitCode(event) {
    event.preventDefault();
    const code = digits.join("");
    if (busy || code.length !== 6) return;
    setMessage("");
    setInfo("");
    setBusy(true);
    try {
      const user = await api(verifyPath, "POST", {
        challengeToken: challenge.challengeToken,
        code,
      });
      onSuccess(user, challenge.action);
    } catch (e) {
      setMessage(authError(e));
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
      const res = await api(resendPath, "POST", {
        challengeToken: challenge.challengeToken,
      });
      setChallenge((prev) => ({ ...prev, ...res }));
      setCooldown(res.retryAfter ?? 60);
      setDigits(emptyDigits);
      setInfo("Новый код отправлен на почту");
    } catch (e) {
      setMessage(authError(e));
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

  return (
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
              onClick={onBack}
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
                      ref={(el) => { otpRefs.current[i] = el; }}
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
            {busy ? "Проверка…" : submitLabel}
          </button>
          <div className="verify-actions">
            <button
                type="button"
                className="textbtn"
                disabled={busy}
                onClick={onBack}
            >
              <ChevronLeft size={15} />
              {backLabel}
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
  );
}