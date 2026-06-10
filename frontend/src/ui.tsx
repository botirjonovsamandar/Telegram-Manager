import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import type {
  Launchability,
  ProfileStatus,
  ProviderType,
  ProxyStatus,
  ProxyType,
} from "./types";

/* ---------------- Toasts ---------------- */
type ToastKind = "success" | "error" | "info";
interface Toast {
  id: number;
  kind: ToastKind;
  title: string;
  msg?: string;
}
interface ToastCtx {
  push: (kind: ToastKind, title: string, msg?: string) => void;
  success: (title: string, msg?: string) => void;
  error: (title: string, msg?: string) => void;
  info: (title: string, msg?: string) => void;
}
const ToastContext = createContext<ToastCtx | null>(null);

export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const push = useCallback((kind: ToastKind, title: string, msg?: string) => {
    const id = Date.now() + Math.random();
    setToasts((t) => [...t, { id, kind, title, msg }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), kind === "error" ? 7000 : 4000);
  }, []);
  const ctx: ToastCtx = {
    push,
    success: (t, m) => push("success", t, m),
    error: (t, m) => push("error", t, m),
    info: (t, m) => push("info", t, m),
  };
  return (
    <ToastContext.Provider value={ctx}>
      {children}
      <div className="toasts">
        {toasts.map((t) => (
          <div key={t.id} className={`toast ${t.kind}`} onClick={() => setToasts((x) => x.filter((y) => y.id !== t.id))}>
            <div className="t-title">{t.title}</div>
            {t.msg && <div className="t-msg">{t.msg}</div>}
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}
export function useToast(): ToastCtx {
  const c = useContext(ToastContext);
  if (!c) throw new Error("useToast outside provider");
  return c;
}

/* ---------------- Modal ---------------- */
export function Modal({
  title,
  onClose,
  children,
  footer,
  large,
}: {
  title: string;
  onClose: () => void;
  children: React.ReactNode;
  footer?: React.ReactNode;
  large?: boolean;
}) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);
  return (
    <div className="overlay" onMouseDown={onClose}>
      <div className={`modal ${large ? "lg" : ""}`} onMouseDown={(e) => e.stopPropagation()}>
        <div className="modal-head">
          <h2>{title}</h2>
          <button className="btn ghost icon" onClick={onClose}>
            ✕
          </button>
        </div>
        <div className="modal-body">{children}</div>
        {footer && <div className="modal-foot">{footer}</div>}
      </div>
    </div>
  );
}

/* ---------------- Confirm dialog ---------------- */
export function ConfirmModal({
  title,
  message,
  confirmLabel = "Confirm",
  danger,
  requirePhrase,
  onConfirm,
  onClose,
  busy,
}: {
  title: string;
  message: React.ReactNode;
  confirmLabel?: string;
  danger?: boolean;
  requirePhrase?: string;
  onConfirm: () => void;
  onClose: () => void;
  busy?: boolean;
}) {
  const [phrase, setPhrase] = useState("");
  const ok = !requirePhrase || phrase === requirePhrase;
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className={`btn ${danger ? "danger" : "primary"}`} disabled={!ok || busy} onClick={onConfirm}>
            {busy ? <span className="spin" /> : confirmLabel}
          </button>
        </>
      }
    >
      <div style={{ lineHeight: 1.6 }}>{message}</div>
      {requirePhrase && (
        <div className="field mt">
          <label>
            Type <b>{requirePhrase}</b> to confirm
          </label>
          <input type="text" value={phrase} onChange={(e) => setPhrase(e.target.value)} autoFocus />
        </div>
      )}
    </Modal>
  );
}

/* ---------------- Badges ---------------- */
export function StatusBadge({ status }: { status: ProfileStatus }) {
  const map: Record<ProfileStatus, [string, string]> = {
    active: ["green", "Active"],
    needs_login: ["amber", "Needs login"],
    archived: ["gray", "Archived"],
  };
  const [cls, label] = map[status] ?? ["gray", status];
  return <span className={`badge ${cls}`}>{label}</span>;
}

export function LaunchBadge({ value }: { value: Launchability }) {
  const map: Record<Launchability, [string, string]> = {
    launchable: ["green", "Launchable"],
    needs_login: ["amber", "Needs login"],
    not_supported: ["gray", "Not supported"],
    broken_path: ["red", "Broken path"],
    proxy_missing: ["red", "Proxy missing"],
  };
  const [cls, label] = map[value] ?? ["gray", value];
  return <span className={`badge ${cls}`}>{label}</span>;
}

export function ProviderBadge({ value }: { value: ProviderType }) {
  const map: Record<ProviderType, [string, string]> = {
    desktop_workdir: ["blue", "Desktop"],
    imported_tdata: ["cyan", "TData (managed)"],
    external_tdata: ["violet", "TData (external)"],
    session_file: ["gray", "Session file"],
    tdlib_profile: ["gray", "TDLib"],
  };
  const [cls, label] = map[value] ?? ["gray", value];
  return <span className={`badge ${cls}`}>{label}</span>;
}

export function ProxyTypeBadge({ value }: { value: ProxyType }) {
  const map: Record<ProxyType, string> = { socks5: "blue", mtproto: "violet", http: "gray" };
  return <span className={`badge ${map[value] ?? "gray"}`}>{value.toUpperCase()}</span>;
}

export function ProxyStatusBadge({ value }: { value: ProxyStatus }) {
  const map: Record<ProxyStatus, [string, string]> = {
    active: ["green", "Active"],
    disabled: ["gray", "Disabled"],
    failed: ["red", "Failed"],
  };
  const [cls, label] = map[value] ?? ["gray", value];
  return <span className={`badge ${cls}`}>{label}</span>;
}

/* ---------------- Tag editor ---------------- */
export function TagEditor({ tags, onChange }: { tags: string[]; onChange: (t: string[]) => void }) {
  const [input, setInput] = useState("");
  const add = () => {
    const v = input.trim();
    if (v && !tags.some((t) => t.toLowerCase() === v.toLowerCase())) onChange([...tags, v]);
    setInput("");
  };
  return (
    <div>
      <div className="chips" style={{ marginBottom: tags.length ? 8 : 0 }}>
        {tags.map((t) => (
          <span key={t} className="chip">
            {t}
            <span className="x" onClick={() => onChange(tags.filter((x) => x !== t))}>
              ✕
            </span>
          </span>
        ))}
      </div>
      <div className="inline-input">
        <input
          type="text"
          placeholder="Add tag and press Enter"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              add();
            }
          }}
        />
        <button className="btn sm" onClick={add} type="button">
          Add
        </button>
      </div>
    </div>
  );
}

/* ---------------- Helpers ---------------- */
export function fmtBytes(n: number): string {
  if (!n) return "0 B";
  const u = ["B", "KB", "MB", "GB", "TB"];
  const i = Math.floor(Math.log(n) / Math.log(1024));
  return `${(n / Math.pow(1024, i)).toFixed(i ? 1 : 0)} ${u[i]}`;
}

export function fmtDate(s: string | null): string {
  if (!s) return "—";
  const d = new Date(s);
  if (isNaN(d.getTime())) return "—";
  return d.toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function fmtRelative(s: string | null): string {
  if (!s) return "Never";
  const d = new Date(s).getTime();
  if (isNaN(d)) return "—";
  const diff = Date.now() - d;
  const min = Math.floor(diff / 60000);
  if (min < 1) return "just now";
  if (min < 60) return `${min}m ago`;
  const h = Math.floor(min / 60);
  if (h < 24) return `${h}h ago`;
  const days = Math.floor(h / 24);
  if (days < 30) return `${days}d ago`;
  return fmtDate(s);
}
