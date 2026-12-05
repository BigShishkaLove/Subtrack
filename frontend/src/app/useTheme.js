import { useLayoutEffect, useState, useSyncExternalStore } from "react";
import { read, stash } from "../services/preferences.js";

const darkScheme = window.matchMedia?.("(prefers-color-scheme: dark)");

function systemIsDark() {
  return darkScheme?.matches ?? false;
}

function subscribeToSystemTheme(notify) {
  if (!darkScheme) return () => {};
  if (darkScheme.addEventListener) {
    darkScheme.addEventListener("change", notify);
    return () => darkScheme.removeEventListener("change", notify);
  }
  darkScheme.addListener(notify);
  return () => darkScheme.removeListener(notify);
}

export function useTheme() {
  const [preference, setPreference] = useState(() => {
    const saved = read("theme", "system");
    return saved === "light" || saved === "dark" ? saved : "system";
  });
  const isDark = useSyncExternalStore(subscribeToSystemTheme, systemIsDark);
  const systemTheme = isDark ? "dark" : "light";
  const resolved = preference === "system" ? systemTheme : preference;

  useLayoutEffect(() => {
    document.documentElement.dataset.theme = resolved;
  }, [resolved]);

  function selectTheme(value) {
    setPreference(value);
    stash("theme", value);
  }

  return { preference, resolved, selectTheme };
}
