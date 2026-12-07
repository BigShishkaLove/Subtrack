import React, { useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import { Check, ChevronDown } from "lucide-react";
import { createPortal } from "react-dom";

export default function Select({ children, value, onValueChange, "aria-label": label }) {
  const options = React.Children.toArray(children).map(({ props }) => ({
    label: String(props.children),
    value: String(props.value ?? props.children),
  }));
  const selected = options.findIndex((option) => option.value === String(value));
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(selected);
  const [position, setPosition] = useState({});
  const trigger = useRef(null);
  const menu = useRef(null);
  const revealActive = useRef(true);
  const search = useRef({ prefix: "", time: 0 });
  const listId = useId();

  useLayoutEffect(() => {
    if (!open) return;
    function place() {
      const rect = trigger.current.getBoundingClientRect();
      const width = Math.min(rect.width, document.documentElement.clientWidth - 16);
      // Measure the wrapped options at the width they will actually use.
      menu.current.style.width = width + "px";
      const nav = document.querySelector(".page-nav");
      const fixedNav = nav && !trigger.current.closest("dialog") && getComputedStyle(nav).position === "fixed";
      const bottomEdge = fixedNav ? nav.getBoundingClientRect().top : window.innerHeight;
      const below = bottomEdge - rect.bottom - 12;
      const above = rect.top - 12;
      const flip = below < Math.min(menu.current.scrollHeight, 280) && above > below;
      setPosition({
        width,
        left: Math.max(8, Math.min(rect.left, window.innerWidth - width - 8)),
        ...(flip ? { bottom: window.innerHeight - rect.top + 5 } : { top: rect.bottom + 5 }),
        maxHeight: Math.max(0, Math.min(280, flip ? above : below)),
      });
    }
    function onScroll(event) {
      if (!menu.current.contains(event.target)) place();
    }
    place();
    window.addEventListener("resize", place);
    document.addEventListener("scroll", onScroll, true);
    return () => {
      window.removeEventListener("resize", place);
      document.removeEventListener("scroll", onScroll, true);
    };
  }, [open]);

  useEffect(() => {
    if (!open || !revealActive.current) return;
    menu.current.children[active]?.scrollIntoView({ block: "nearest" });
  }, [open, active]);

  useEffect(() => {
    if (!open) return;
    function dismiss(event) {
      if (!trigger.current.contains(event.target) && !menu.current.contains(event.target)) setOpen(false);
    }
    document.addEventListener("pointerdown", dismiss);
    document.addEventListener("focusin", dismiss);
    return () => {
      document.removeEventListener("pointerdown", dismiss);
      document.removeEventListener("focusin", dismiss);
    };
  }, [open]);

  function choose(index) {
    if (!options[index]) return;
    onValueChange(options[index].value);
    setOpen(false);
  }
  function handleKey(event) {
    revealActive.current = true;
    const key = event.key;
    if (key === "Tab") {
      setOpen(false);
      return;
    }
    if (key === "Escape" && open) {
      event.preventDefault();
      event.stopPropagation();
      setOpen(false);
    } else if (key === "Enter" || key === " ") {
      event.preventDefault();
      if (open) choose(active);
      else {
        setActive(selected);
        setOpen(true);
      }
    } else if (["ArrowDown", "ArrowUp", "Home", "End"].includes(key)) {
      event.preventDefault();
      const last = options.length - 1;
      const current = open ? active : selected;
      const next = { Home: 0, End: last, ArrowDown: Math.min(last, current + 1), ArrowUp: Math.max(0, current - 1) };
      setActive(next[key]);
      setOpen(true);
    } else if (key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
      const now = Date.now();
      const prefix = (now - search.current.time < 700 ? search.current.prefix : "") + key.toLocaleLowerCase("ru");
      search.current = { prefix, time: now };
      const index = options.findIndex((option) => option.label.toLocaleLowerCase("ru").startsWith(prefix));
      if (index >= 0) {
        setActive(index);
        setOpen(true);
      }
    }
  }

  return (
    <>
      <button
        type="button" className="select" role="combobox" ref={trigger}
        aria-label={label} aria-expanded={open} aria-haspopup="listbox"
        aria-controls={open ? listId : undefined}
        aria-activedescendant={open ? listId + "-" + active : undefined}
        onKeyDown={handleKey}
        onClick={() => { revealActive.current = true; trigger.current.focus(); setActive(selected); setOpen(!open); }}
      >
        {options[selected]?.label}<ChevronDown size={15} aria-hidden="true" />
      </button>
      {open && createPortal(
        <div ref={menu} role="listbox" id={listId} aria-label={label} className="select-menu" style={position}>
          {options.map((option, i) => (
            <div key={option.value} id={listId + "-" + i} role="option"
              aria-selected={selected === i} className={i === active ? "highlight" : ""}
              onPointerMove={() => { revealActive.current = false; setActive(i); }}
              onMouseDown={(event) => event.preventDefault()}
              onClick={(event) => { event.preventDefault(); choose(i); }}
            >
              <span>{option.label}</span>{selected === i && <Check size={15} aria-hidden="true" />}
            </div>
          ))}
        </div>,
        trigger.current.closest("dialog") || document.body
      )}
    </>
  );
}
