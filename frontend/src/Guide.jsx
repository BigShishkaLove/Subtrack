import React, { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Bell, ChartColumnIncreasing, Plus, X } from "lucide-react";
import { money } from "./model";

export const guideSteps = [
  { page: "overview", title: "Добро пожаловать в Subtrack!" },
  { page: "overview", target: "add", section: "Обзор", title: "Добавьте подписку", Icon: Plus },
  { page: "analytics", target: "period", section: "Аналитика", title: "Посмотрите расходы за год", Icon: ChartColumnIncreasing },
  { page: "settings", target: "days", section: "Настройки", title: "Выберите срок напоминания", Icon: Bell },
];

const clamp = (value, min, max) => Math.max(min, Math.min(value, max));

// Leave both the live control and its companion card available to assistive technology.
function isolateTarget(target, layer) {
  const hidden = [];
  const shell = layer.closest(".shell");
  for (let node = target; node && node !== shell; node = node.parentElement) {
    for (const sibling of node.parentElement.children) {
      if (sibling === node || sibling === layer || sibling.matches(".toast, [inert]")) continue;
      sibling.setAttribute("inert", "");
      hidden.push(sibling);
    }
  }
  return () => hidden.forEach((element) => element.removeAttribute("inert"));
}

export default function Guide({ step, hasSubs, annual, annualTotal, onStep, onClose }) {
  const { target: targetName, section, title, Icon } = guideSteps[step];
  const welcome = step === 0;
  const last = step === guideSteps.length - 1;
  const layer = useRef(null);
  const card = useRef(null);
  const ring = useRef(null);
  const heading = useRef(null);
  const transition = useRef(null);
  const [leaving, setLeaving] = useState(false);

  useLayoutEffect(() => {
    if (!targetName) {
      const restore = isolateTarget(layer.current, layer.current);
      heading.current.focus({ preventScroll: true });
      return () => {
        restore();
        clearTimeout(transition.current);
      };
    }
    const target = document.querySelector('[data-guide="' + targetName + '"]');
    if (!target) return;
    const restore = isolateTarget(target, layer.current);
    const viewport = window.visualViewport;
    const root = document.documentElement;
    const compact = () => window.matchMedia("(max-width: 720px)").matches;

    function position(reveal = false) {
      const left = viewport?.offsetLeft || 0;
      const top = viewport?.offsetTop || 0;
      const width = viewport?.width || root.clientWidth;
      const height = viewport?.height || window.innerHeight;
      const panel = card.current;
      const mobile = compact();
      panel.style.maxHeight = Math.floor(height * (mobile ? 0.52 : 0.86)) + "px";
      panel.style.width = Math.min(mobile ? width : 352, width - 24) + "px";
      const box = panel.getBoundingClientRect();
      const header = document.querySelector(".topbar");
      const safeTop = getComputedStyle(header).position === "sticky"
        ? Math.max(top, header.getBoundingClientRect().bottom) + 12 : top + 12;
      const bottom = top + height - 12;
      const sheetTop = bottom - box.height;
      root.style.setProperty("--guide-space", mobile ? box.height + 38 + "px" : "0px");
      let rect = target.getBoundingClientRect();
      if (reveal) {
        const limit = mobile ? sheetTop - 18 : bottom - 8;
        const distance = rect.top < safeTop ? rect.top - safeTop : Math.max(0, rect.bottom - limit);
        if (distance) window.scrollBy({ top: distance, behavior: "instant" });
        rect = target.getBoundingClientRect();
      }
      Object.assign(ring.current.style, {
        left: rect.left - 5 + "px", top: rect.top - 5 + "px",
        width: rect.width + 10 + "px", height: rect.height + 10 + "px",
      });

      let x = left + 12;
      let y = sheetTop;
      if (!mobile) {
        const rightEdge = left + width - 12;
        const beside = rect.right + 18;
        if (beside + box.width <= rightEdge || rect.left - 18 - box.width >= left + 12) {
          x = beside + box.width <= rightEdge ? beside : rect.left - 18 - box.width;
          y = rect.top;
        } else {
          x = clamp(rect.left, left + 12, rightEdge - box.width);
          y = rect.bottom + 18 + box.height <= bottom ? rect.bottom + 18 : rect.top - box.height - 18;
        }
        y = clamp(y, top + 12, bottom - box.height);
      }
      panel.style.left = x + "px";
      panel.style.top = y + "px";
    }

    const place = () => position();
    const reveal = () => position(true);
    reveal();
    heading.current.focus({ preventScroll: true });
    const observer = new ResizeObserver(reveal);
    observer.observe(card.current);
    observer.observe(target);
    window.addEventListener("scroll", place, true);
    window.addEventListener("resize", reveal);
    viewport?.addEventListener("resize", reveal);
    viewport?.addEventListener("scroll", place);
    return () => {
      observer.disconnect();
      window.removeEventListener("scroll", place, true);
      window.removeEventListener("resize", reveal);
      viewport?.removeEventListener("resize", reveal);
      viewport?.removeEventListener("scroll", place);
      root.style.removeProperty("--guide-space");
      restore();
      clearTimeout(transition.current);
    };
  }, [targetName]);

  useEffect(() => {
    function keyboard(event) {
      if (event.key === "Escape") {
        event.preventDefault();
        onClose();
      }
      if (event.key !== "Tab") return;
      const target = targetName && document.querySelector('[data-guide="' + targetName + '"]');
      const selector = "button:not(:disabled), input:not(:disabled)";
      const controls = target?.matches(selector) ? [target] : [...(target?.querySelectorAll(selector) || [])];
      controls.push(...card.current.querySelectorAll(selector));
      const index = controls.indexOf(document.activeElement);
      const next = index < 0 ? (event.shiftKey ? controls.length - 1 : 0)
        : (index + (event.shiftKey ? -1 : 1) + controls.length) % controls.length;
      event.preventDefault();
      controls[next]?.focus({ preventScroll: true });
    }
    document.addEventListener("keydown", keyboard);
    return () => document.removeEventListener("keydown", keyboard);
  }, [targetName, onClose]);

  function move(next) {
    if (transition.current !== null) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      onStep(next);
      return;
    }
    setLeaving(true);
    transition.current = setTimeout(() => onStep(next), 90);
  }

  let message = "Выберите сервис и укажите дату оплаты — она появится в ближайших списаниях.";
  if (welcome) message = "В Subtrack все ваши подписки собраны в одном месте. За три шага вы узнаете, как добавить подписку, посмотреть расходы за год и настроить напоминание о списании.";
  if (targetName === "period") {
    if (!hasSubs) message = "Когда вы добавите первую подписку, здесь появятся расходы за месяц и за год.";
    else if (annual) message = "При текущих тарифах подписки обойдутся в " + money(annualTotal) + " за год.";
    else message = "Нажмите «Год», чтобы увидеть расходы при текущих тарифах. Можно сразу перейти дальше.";
  }
  if (targetName === "days") message = "После гида укажите, за сколько дней напомнить об оплате. Выберите 0 для напоминания в день списания.";

  return (
    <div ref={layer} className={"guide-layer" + (welcome ? " guide-welcome" : "") + (leaving ? " leaving" : "")}>
      {!welcome && <div ref={ring} className="guide-ring" aria-hidden="true" />}
      <section ref={card} className="guide-card" role="dialog" aria-modal={welcome || undefined} aria-labelledby="guide-title" aria-describedby="guide-copy">
        <div className="guide-meta">
          {welcome ? (
            <img className="guide-brand" src="/subtrack-mark.png" alt="" />
          ) : (
            <>
              <span className="guide-icon"><Icon size={18} aria-hidden="true" /></span>
              <span>{section} · Шаг {step} из {guideSteps.length - 1}</span>
            </>
          )}
          <button className="iconbtn" aria-label="Закрыть гид" onClick={onClose}><X size={17} /></button>
        </div>
        <h2 id="guide-title" ref={heading} tabIndex={-1}>{title}</h2>
        <p id="guide-copy" aria-live="polite">{message}</p>
        {!welcome && (
          <div className="guide-progress" aria-hidden="true">
            {guideSteps.slice(1).map((item, i) => <i key={item.target} className={i < step ? "filled" : ""} />)}
          </div>
        )}
        <div className="guide-actions">
          {welcome
            ? <button className="borderbtn" onClick={onClose}>Пропустить</button>
            : <button className="borderbtn" onClick={() => move(step - 1)}>Назад</button>}
          <button className="primarybtn" onClick={() => last ? onClose() : move(step + 1)}>
            {welcome ? "Начать гид" : last ? "Завершить" : "Далее"}
          </button>
        </div>
      </section>
    </div>
  );
}