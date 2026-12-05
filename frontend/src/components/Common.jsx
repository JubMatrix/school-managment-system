import { useEffect } from "react";
import Icon from "./Icon.jsx";
import { avatarColor, gradeClass, initials } from "../utils.js";

export function Avatar({ name, size = 40 }) {
  return (
    <span className="avatar" style={{ width: size, height: size, background: avatarColor(name), fontSize: size * 0.38 }} aria-hidden="true">
      {initials(name)}
    </span>
  );
}

export function GradeBadge({ grade }) {
  return <span className={"grade " + gradeClass(grade)}>{grade}</span>;
}

export function Modal({ title, onClose, children, wide }) {
  useEffect(() => {
    const onKey = (e) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = "";
    };
  }, [onClose]);

  return (
    <div className="modal" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className={"modal-box" + (wide ? " wide" : "")} role="dialog" aria-modal="true" aria-label={title}>
        <div className="modal-head">
          <h3>{title}</h3>
          <button className="icon-btn" onClick={onClose} aria-label="Close"><Icon name="close" /></button>
        </div>
        <div className="modal-body">{children}</div>
      </div>
    </div>
  );
}

export function Status({ msg }) {
  if (!msg) return null;
  return <p className={"form-status " + (msg.ok ? "ok" : "err")} role="status">{msg.text}</p>;
}

export function Loading({ text = "Loading…" }) {
  return <p className="loading"><span className="spinner" /> {text}</p>;
}

export function Empty({ text }) {
  return <p className="empty">{text}</p>;
}

// Simple horizontal bar chart: items = [{label, value, color?, note?}]
export function Bars({ items, max, suffix = "" }) {
  const top = max || Math.max(1, ...items.map((i) => i.value));
  return (
    <div className="bars">
      {items.map((i) => (
        <div className="bar-row" key={i.label}>
          <span className="bar-label">{i.label}</span>
          <span className="bar-track"><i style={{ width: `${(i.value / top) * 100}%`, background: i.color }} /></span>
          <span className="bar-value">{i.note ?? i.value + suffix}</span>
        </div>
      ))}
    </div>
  );
}

// Simple vertical column chart.
export function Columns({ items, max, height = 150 }) {
  const top = max || Math.max(1, ...items.map((i) => i.value));
  return (
    <div className="columns" style={{ height }}>
      {items.map((i) => (
        <div className="col" key={i.label} title={`${i.label}: ${i.note ?? i.value}`}>
          <span className="col-value">{i.note ?? i.value}</span>
          <span className="col-bar" style={{ height: `${Math.max(2, (i.value / top) * 100)}%`, background: i.color }} />
          <span className="col-label">{i.label}</span>
        </div>
      ))}
    </div>
  );
}

export function Pager({ data, onPage }) {
  if (!data || data.total_pages <= 1) return null;
  return (
    <div className="pager">
      <button className="btn btn-ghost btn-sm" disabled={data.page <= 1} onClick={() => onPage(data.page - 1)}>Previous</button>
      <span>Page {data.page} of {data.total_pages} · {data.total} total</span>
      <button className="btn btn-ghost btn-sm" disabled={data.page >= data.total_pages} onClick={() => onPage(data.page + 1)}>Next</button>
    </div>
  );
}
