import React, { useEffect, useState } from "react";
import { ChevronRight, Plus, Search } from "lucide-react";
import { api } from "../../services/api.js";
import { Logo } from "../../ui/Logo.jsx";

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
  const [q, setQ] = useState(""),
      [results, setResults] = useState(null),
      [error, setError] = useState("");
  useEffect(() => {
    let stale = false;
    setResults(null);
    setError("");
    if (!q.trim()) return;
    const t = setTimeout(
        () =>
            api("catalog?q=" + encodeURIComponent(q.trim()))
                .then((r) => {
                  if (!stale) setResults(r);
                })
                .catch((e) => {
                  if (!stale) setError(e.message);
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
              onChange={(e) => setQ(e.target.value)}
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
