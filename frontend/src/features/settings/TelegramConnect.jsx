import React, { useEffect, useRef, useState } from "react";
import { Check, Send, Unlink } from "lucide-react";
import { api } from "../../services/api.js";
import { QRCode } from "../../ui/QRCode.jsx";

const POLL_MS = 2000;

export function TelegramConnect({ account, onLinked, onUnlinked }) {
  const [link, setLink] = useState(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const linked = useRef(onLinked);
  linked.current = onLinked;

  useEffect(() => {
    if (!link) return undefined;
    let stopped = false;
    let inFlight = false;
    const deadline = Date.now() + link.expiresIn * 1000;
    const timer = setInterval(async () => {
      if (Date.now() > deadline) {
        setLink(null);
        setErr("Время подключения истекло. Попробуйте ещё раз.");
        return;
      }
      if (inFlight) return;
      inFlight = true;
      try {
        const me = await api("me");
        if (!stopped && me.telegramLinked && me.telegramOn) {
          setLink(null);
          linked.current(me);
        }
      } catch {
      } finally {
        inFlight = false;
      }
    }, POLL_MS);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [link]);

  async function start() {
    setBusy(true);
    setErr("");
    try {
      const res = await api("telegram/link", "POST");
      setLink(res);
    } catch (e) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  }

  async function unlink() {
    setBusy(true);
    setErr("");
    try {
      await api("telegram/link", "DELETE");
      setLink(null);
      onUnlinked();
    } catch (e) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  }

  if (account.telegramLinked) {
    return (
        <div className="channel-link">
        <span className="tg-status">
          <Check size={15} aria-hidden="true" />
          Бот подключён
        </span>
          <button type="button" className="borderbtn" disabled={busy} onClick={unlink}>
            <Unlink size={15} />
            Отвязать
          </button>
          {err && <small role="alert">{err}</small>}
        </div>
    );
  }

  return (
      <div className="tg-connect">
        {link ? (
            <div className="tg-qr-box">
              <QRCode value={link.url} size={156} label="QR-код для перехода к Telegram-боту" />
              <div className="tg-qr-actions">
                <a className="borderbtn" href={link.url} target="_blank" rel="noreferrer">
                  <Send size={16} />
                  Открыть бота
                </a>
                <small>
                  Отсканируйте QR-код телефоном или откройте бота и нажмите Start —
                  подключение завершится автоматически.
                </small>
              </div>
            </div>
        ) : (
            <div className="channel-link">
              <button type="button" className="borderbtn" disabled={busy} onClick={start}>
                <Send size={16} />
                Подключить через Telegram
              </button>
            </div>
        )}
        {err && <small role="alert">{err}</small>}
      </div>
  );
}