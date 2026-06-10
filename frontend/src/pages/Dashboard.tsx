import { useEffect, useState } from "react";
import { DashboardAPI, onEvent } from "../api";
import type { DashboardStats } from "../types";
import { fmtRelative } from "../ui";

const STAT_CARDS: { key: keyof DashboardStats; label: string; color: string }[] = [
  { key: "totalProfiles", label: "Total accounts", color: "var(--accent)" },
  { key: "active", label: "Active", color: "var(--green)" },
  { key: "needsLogin", label: "Needs login", color: "var(--amber)" },
  { key: "running", label: "Running now", color: "var(--cyan)" },
  { key: "noBackup", label: "No backup", color: "var(--red)" },
  { key: "backupOutdated", label: "Backup outdated", color: "var(--amber)" },
  { key: "proxyFailed", label: "Proxy failed", color: "var(--red)" },
  { key: "totalProxies", label: "Proxies", color: "var(--violet)" },
];

export default function Dashboard({
  onOpenDetails,
  goAccounts,
}: {
  onOpenDetails: (id: number) => void;
  goAccounts: () => void;
}) {
  const [stats, setStats] = useState<DashboardStats | null>(null);

  const load = () => DashboardAPI.stats().then(setStats).catch(() => setStats(null));
  useEffect(() => {
    load();
    const offs = [
      onEvent("profiles:changed", load),
      onEvent("backups:changed", load),
      onEvent("proxies:changed", load),
      onEvent("launch:progress", load),
    ];
    const iv = setInterval(load, 5000);
    return () => {
      offs.forEach((o) => o());
      clearInterval(iv);
    };
  }, []);

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Dashboard</h1>
          <div className="sub">Overview of your Telegram profiles</div>
        </div>
        <div style={{ flex: 1 }} />
        <button className="btn" onClick={goAccounts}>
          Manage accounts →
        </button>
      </div>

      <div className="page">
        <div className="grid stat-grid">
          {STAT_CARDS.map((c) => (
            <div key={c.key} className="stat-card">
              <div className="label">
                <span className="dot" style={{ background: c.color }} />
                {c.label}
              </div>
              <div className="value">{stats ? (stats[c.key] as number) : "—"}</div>
            </div>
          ))}
        </div>

        <div className="grid" style={{ gridTemplateColumns: "1fr 1fr", marginTop: 18 }}>
          <div className="card">
            <div className="flex" style={{ justifyContent: "space-between", marginBottom: 12 }}>
              <b>Recent launches</b>
            </div>
            {!stats?.recentLaunches?.length ? (
              <div className="muted">No launches yet.</div>
            ) : (
              <div>
                {stats.recentLaunches.map((l) => (
                  <div key={l.id} className="log-line">
                    <span className={`badge ${l.result === "ok" ? "green" : "red"}`}>{l.result || "?"}</span>
                    <a className="link" onClick={() => onOpenDetails(l.profileId)}>
                      {l.profileCode}
                    </a>
                    <span className="muted" style={{ flex: 1 }}>
                      {l.profileTitle}
                    </span>
                    <span className="muted nowrap">{fmtRelative(l.launchedAt)}</span>
                  </div>
                ))}
              </div>
            )}
          </div>

          <div className="card">
            <div className="flex" style={{ justifyContent: "space-between", marginBottom: 12 }}>
              <b>Recent backups</b>
            </div>
            {!stats?.recentBackups?.length ? (
              <div className="muted">No backups yet.</div>
            ) : (
              <div>
                {stats.recentBackups.map((b) => (
                  <div key={b.id} className="log-line">
                    <span className={`badge ${b.status === "ok" ? "green" : "red"}`}>{b.status}</span>
                    <a className="link" onClick={() => onOpenDetails(b.profileId)}>
                      {b.profileCode}
                    </a>
                    <span className="muted" style={{ flex: 1 }}>
                      {b.encrypted ? "🔒 encrypted" : "unencrypted"}
                    </span>
                    <span className="muted nowrap">{fmtRelative(b.createdAt)}</span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </>
  );
}
