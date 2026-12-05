import React, { useState } from "react";
import { Trash2 } from "lucide-react";
import { atMonth, iso, today } from "../../domain/dates.js";
import { categories } from "../../domain/subscriptions.js";
import Select from "../../ui/Select.jsx";
import { Logo } from "../../ui/Logo.jsx";
import { Modal } from "../../ui/Modal.jsx";
import { CatalogPicker } from "./CatalogPicker.jsx";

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
  const [s, setS] = useState(edit || (initial ? blank(initial) : null)),
      [confirm, setConfirm] = useState(false),
      [busy, setBusy] = useState(false),
      [error, setError] = useState("");
  function set(k, v) {
    setS({ ...s, [k]: v });
  }
  async function submit(e) {
    e?.preventDefault();
    if (busy) return;
    setBusy(true);
    setError("");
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
      setError(e.message);
    } finally {
      setBusy(false);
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
                <button className="borderbtn" onClick={() => setConfirm(false)}>
                  Отмена
                </button>
                <button className="dangerbtn" disabled={busy} onClick={submit}>
                  Удалить
                </button>
              </div>
            </>
        ) : !s ? (
            <CatalogPicker catalog={catalog} onPick={(c) => setS(blank(c))} />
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
                    <button type="button" className="textbtn" onClick={() => setS(null)}>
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
                        onClick={() => setConfirm(true)}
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
