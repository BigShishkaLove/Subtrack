import React, { useEffect, useState } from "react";
import { read } from "../services/preferences.js";
import { api, hosted } from "../services/api.js";
import { Auth } from "../features/auth/Auth.jsx";
import { Workspace } from "./Workspace.jsx";

export function App() {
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
