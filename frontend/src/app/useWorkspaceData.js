import { useEffect, useState } from "react";
import { api } from "../services/api.js";

export function useWorkspaceData(initialAccount, notify) {
  const [catalog, setCatalog] = useState([]);
  const [subs, setSubscriptions] = useState([]);
  const [account, setAccount] = useState(initialAccount);
  const [channels, setChannels] = useState({});
  const [ready, setReady] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => { init(); }, []);
  async function init() {
    setError("");
    try {
      const [health, services, items] = await Promise.all([
        api("health"), api("catalog"), api("subscriptions"),
      ]);
      setChannels(health);
      setCatalog(services);
      setSubscriptions(items);
      setReady(true);
    } catch {
      setError("Не удалось загрузить данные. Проверьте соединение и повторите попытку.");
    }
  }
  async function save(s) {
    const saved = await api("subscriptions" + (s.id ? "/" + s.id : ""),
      s.id ? "PUT" : "POST", s);
    setSubscriptions(items => s.id ? items.map(v => v.id === s.id ? saved : v) : [...items, saved]);
    notify(s.id ? "Изменения сохранены" : "Подписка добавлена");
  }
  async function remove(id) {
    await api("subscriptions/" + id, "DELETE");
    setSubscriptions(items => items.filter(s => s.id !== id));
    notify("Подписка удалена");
  }
  async function saveProfile(s) {
    setAccount(await api("me", "PUT", s));
    notify("Настройки сохранены");
  }
  return { catalog, subs, account, channels, ready, error, init, save, remove, saveProfile, setAccount };
}
