import { useEffect, useState } from "react";
import { SettingsAPI, SystemAPI, errMsg } from "../api";
import type { AppInfo, Settings as SettingsT } from "../types";
import { useToast } from "../ui";

export default function Settings({ onThemeChange }: { onThemeChange: (t: string) => void }) {
  const toast = useToast();
  const [s, setS] = useState<SettingsT | null>(null);
  const [info, setInfo] = useState<AppInfo | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    SettingsAPI.get().then(setS).catch((e) => toast.error("Load failed", errMsg(e)));
    SystemAPI.appInfo().then(setInfo).catch(() => {});
  }, []);

  if (!s) {
    return (
      <div className="empty">
        <span className="spin" /> Loading…
      </div>
    );
  }

  const set = (k: keyof SettingsT, v: any) => setS((prev) => (prev ? { ...prev, [k]: v } : prev));

  const pickExe = async () => {
    const f = await SystemAPI.selectFile("Locate Telegram.exe").catch(() => "");
    if (f) set("telegramExePath", f);
  };
  const pickDir = async (k: "profilesRoot" | "backupsRoot") => {
    const d = await SystemAPI.selectDirectory("Select folder").catch(() => "");
    if (d) set(k, d);
  };

  const save = async () => {
    setBusy(true);
    try {
      const updated = await SettingsAPI.update(s);
      setS(updated);
      onThemeChange(updated.theme);
      toast.success("Settings saved");
    } catch (e) {
      toast.error("Save failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Settings</h1>
          <div className="sub">app version {info?.version ?? "…"}</div>
        </div>
        <div style={{ flex: 1 }} />
        <button className="btn primary" onClick={save} disabled={busy}>
          {busy ? <span className="spin" /> : "Save settings"}
        </button>
      </div>

      <div className="page" style={{ maxWidth: 860 }}>
        <div className="section-title">Telegram</div>
        <div className="card">
          <div className="field">
            <label>Telegram.exe path</label>
            <div className="inline-input">
              <input type="text" value={s.telegramExePath} onChange={(e) => set("telegramExePath", e.target.value)} />
              <button className="btn" onClick={pickExe}>
                Browse…
              </button>
            </div>
            {!s.telegramExePath && (
              <div className="warn-box red" style={{ marginTop: 8, marginBottom: 0 }}>
                <span>✕</span>
                <span>
                  Telegram.exe not set. Install official Telegram Desktop or point this to the executable
                  {info?.detectedTelegramExe ? ` (detected: ${info.detectedTelegramExe})` : ""}.
                </span>
              </div>
            )}
            {info?.detectedTelegramExe && s.telegramExePath !== info.detectedTelegramExe && (
              <a className="link" style={{ fontSize: 12.5 }} onClick={() => set("telegramExePath", info.detectedTelegramExe)}>
                Use detected: {info.detectedTelegramExe}
              </a>
            )}
          </div>
        </div>

        <div className="section-title">Storage</div>
        <div className="card">
          <div className="field">
            <label>Profiles root (isolated workdirs live here)</label>
            <div className="inline-input">
              <input type="text" value={s.profilesRoot} onChange={(e) => set("profilesRoot", e.target.value)} />
              <button className="btn" onClick={() => pickDir("profilesRoot")}>
                Browse…
              </button>
            </div>
          </div>
          <div className="field">
            <label>Backups root</label>
            <div className="inline-input">
              <input type="text" value={s.backupsRoot} onChange={(e) => set("backupsRoot", e.target.value)} />
              <button className="btn" onClick={() => pickDir("backupsRoot")}>
                Browse…
              </button>
            </div>
          </div>
          <div className="field" style={{ marginBottom: 0 }}>
            <label>Database (informational — restart required to relocate)</label>
            <div className="path">{s.databasePath}</div>
          </div>
        </div>

        <div className="section-title">Launching</div>
        <div className="card">
          <div className="row">
            <div className="field">
              <label>Max concurrent launches</label>
              <input
                type="number"
                value={s.maxConcurrentLaunches}
                onChange={(e) => set("maxConcurrentLaunches", Number(e.target.value))}
              />
            </div>
            <div className="field">
              <label>Delay between launches (ms)</label>
              <input type="number" value={s.launchDelayMs} onChange={(e) => set("launchDelayMs", Number(e.target.value))} />
            </div>
            <div className="field">
              <label>Launch batch size</label>
              <input type="number" value={s.launchBatchSize} onChange={(e) => set("launchBatchSize", Number(e.target.value))} />
            </div>
          </div>
          <div className="muted" style={{ fontSize: 12.5 }}>
            The delay exists to keep Windows responsive when opening many Telegram instances — it protects your
            CPU/RAM, nothing else.
          </div>
        </div>

        <div className="section-title">Interface & safety</div>
        <div className="card">
          <div className="row">
            <div className="field">
              <label>Theme</label>
              <select value={s.theme} onChange={(e) => set("theme", e.target.value as any)}>
                <option value="dark">Dark</option>
                <option value="light">Light</option>
                <option value="system">System</option>
              </select>
            </div>
            <div className="field">
              <label>Warn if backup older than (days)</label>
              <input type="number" value={s.backupWarnDays} onChange={(e) => set("backupWarnDays", Number(e.target.value))} />
            </div>
          </div>
          <label className="checkbox" style={{ marginBottom: 10 }}>
            <input type="checkbox" checked={s.confirmDangerous} onChange={(e) => set("confirmDangerous", e.target.checked)} />
            Confirm dangerous actions (restore over existing, delete)
          </label>
          <label className="checkbox" style={{ marginBottom: 10 }}>
            <input type="checkbox" checked={s.hideFullPaths} onChange={(e) => set("hideFullPaths", e.target.checked)} />
            Hide full paths in tables (privacy on screenshots)
          </label>
          <label className="checkbox">
            <input type="checkbox" checked={s.encryptBackups} onChange={(e) => set("encryptBackups", e.target.checked)} />
            Encrypt new backups with a password (AES-256-GCM)
          </label>
        </div>

        <div className="section-title">Security notes</div>
        <div className="card">
          <div className="kv">
            <div className="k">Proxy secrets at rest</div>
            <div className="v">
              {info?.secretProtectionAvailable
                ? "Protected with Windows DPAPI (current user)"
                : "Plain (no OS protection on this platform)"}
            </div>
            <div className="k">tdata / session files</div>
            <div className="v">Never decrypted, never parsed — treated as opaque containers</div>
            <div className="k">Recommendation</div>
            <div className="v">Keep the profiles & backups folders on a BitLocker/VeraCrypt volume</div>
          </div>
        </div>
      </div>
    </>
  );
}
