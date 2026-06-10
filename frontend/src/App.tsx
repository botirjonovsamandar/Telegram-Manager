import { useEffect, useState } from "react";
import { DashboardAPI, ProfileAPI, ProxyAPI, SettingsAPI, onEvent } from "./api";
import type { Settings } from "./types";
import Dashboard from "./pages/Dashboard";
import Accounts from "./pages/Accounts";
import Proxies from "./pages/Proxies";
import Backups from "./pages/Backups";
import SessionFiles from "./pages/SessionFiles";
import History from "./pages/LaunchHistory";
import SettingsPage from "./pages/Settings";
import ProfileDetails from "./components/ProfileDetails";

type Page = "dashboard" | "accounts" | "proxies" | "backups" | "sessions" | "history" | "settings";

const NAV: { key: Page; label: string; icon: string }[] = [
  { key: "dashboard", label: "Dashboard", icon: "▤" },
  { key: "accounts", label: "Accounts", icon: "☰" },
  { key: "proxies", label: "Proxies", icon: "⇄" },
  { key: "backups", label: "Backups", icon: "⛁" },
  { key: "sessions", label: "Session Files", icon: "🔑" },
  { key: "history", label: "Launch History", icon: "↻" },
  { key: "settings", label: "Settings", icon: "⚙" },
];

export default function App() {
  const [page, setPage] = useState<Page>("dashboard");
  const [detailsId, setDetailsId] = useState<number | null>(null);
  const [counts, setCounts] = useState({ accounts: 0, proxies: 0 });
  const [settings, setSettings] = useState<Settings | null>(null);

  const applyTheme = (theme: string) => {
    const t = theme === "system" ? (window.matchMedia?.("(prefers-color-scheme: light)").matches ? "light" : "dark") : theme;
    document.documentElement.setAttribute("data-theme", t);
  };

  const loadSettings = async () => {
    try {
      const s = await SettingsAPI.get();
      setSettings(s);
      applyTheme(s.theme);
    } catch {
      /* running outside Wails */
    }
  };

  const refreshCounts = async () => {
    try {
      const [stats, proxies] = await Promise.all([DashboardAPI.stats(), ProxyAPI.list()]);
      setCounts({ accounts: stats.totalProfiles, proxies: proxies.length });
    } catch {
      /* ignore */
    }
  };

  useEffect(() => {
    loadSettings();
    refreshCounts();
    const off1 = onEvent("profiles:changed", refreshCounts);
    const off2 = onEvent("proxies:changed", refreshCounts);
    return () => {
      off1();
      off2();
    };
  }, []);

  const openDetails = (id: number) => setDetailsId(id);

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">
          <div className="logo">TG</div>
          <div>
            <div className="title">Account Control</div>
            <div className="sub">Panel</div>
          </div>
        </div>
        {NAV.map((n) => (
          <button
            key={n.key}
            className={`nav-item ${page === n.key ? "active" : ""}`}
            onClick={() => setPage(n.key)}
          >
            <span className="ico">{n.icon}</span>
            <span>{n.label}</span>
            {n.key === "accounts" && counts.accounts > 0 && <span className="badge-count">{counts.accounts}</span>}
            {n.key === "proxies" && counts.proxies > 0 && <span className="badge-count">{counts.proxies}</span>}
          </button>
        ))}
        <div className="spacer" />
        <div className="footnote">
          Local manager for official Telegram Desktop. No automation, no spam, no session extraction.
        </div>
      </aside>

      <main className="main">
        {page === "dashboard" && <Dashboard onOpenDetails={openDetails} goAccounts={() => setPage("accounts")} />}
        {page === "accounts" && <Accounts onOpenDetails={openDetails} />}
        {page === "proxies" && <Proxies />}
        {page === "backups" && <Backups onOpenDetails={openDetails} />}
        {page === "sessions" && <SessionFiles onOpenDetails={openDetails} />}
        {page === "history" && <History onOpenDetails={openDetails} />}
        {page === "settings" && <SettingsPage onThemeChange={() => loadSettings()} />}
      </main>

      {detailsId !== null && (
        <ProfileDetails
          profileId={detailsId}
          onClose={() => setDetailsId(null)}
          hideFullPaths={settings?.hideFullPaths ?? false}
        />
      )}
    </div>
  );
}
