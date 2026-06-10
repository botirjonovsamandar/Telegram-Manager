import { Modal } from "../ui";

export interface BatchLine {
  code: string;
  ok: boolean | null; // null = pending/in progress
  message?: string;
}

export default function BatchProgressModal({
  title,
  lines,
  index,
  total,
  done,
  onClose,
}: {
  title: string;
  lines: BatchLine[];
  index: number;
  total: number;
  done: boolean;
  onClose: () => void;
}) {
  const pct = total ? Math.round((index / total) * 100) : 0;
  const okCount = lines.filter((l) => l.ok === true).length;
  const failCount = lines.filter((l) => l.ok === false).length;
  return (
    <Modal
      title={title}
      onClose={done ? onClose : () => {}}
      footer={
        <button className="btn primary" onClick={onClose} disabled={!done}>
          {done ? "Close" : "Running…"}
        </button>
      }
    >
      <div className="flex" style={{ justifyContent: "space-between", marginBottom: 8 }}>
        <span className="muted">
          {done ? "Completed" : "In progress"} — {index}/{total}
        </span>
        <span className="muted">
          ✓ {okCount} {failCount > 0 && <span style={{ color: "var(--red)" }}>· ✕ {failCount}</span>}
        </span>
      </div>
      <div className="progress" style={{ marginBottom: 14 }}>
        <div style={{ width: `${done ? 100 : pct}%` }} />
      </div>
      <div style={{ maxHeight: 320, overflowY: "auto" }}>
        {lines.map((l, i) => (
          <div key={i} className="log-line">
            <span className={`badge ${l.ok === null ? "gray" : l.ok ? "green" : "red"}`}>
              {l.ok === null ? "…" : l.ok ? "ok" : "fail"}
            </span>
            <b>{l.code}</b>
            <span className="muted" style={{ flex: 1 }}>
              {l.message}
            </span>
          </div>
        ))}
        {!lines.length && <div className="muted">Starting…</div>}
      </div>
    </Modal>
  );
}
