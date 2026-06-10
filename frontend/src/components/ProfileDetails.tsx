import { useEffect, useState } from "react";
import {
  BackupAPI,
  LaunchAPI,
  ProfileAPI,
  ProxyAPI,
  SettingsAPI,
  SystemAPI,
  TDataAPI,
  copyText,
  errMsg,
  onEvent,
} from "../api";
import type { Backup, LaunchHistoryEntry, Profile, Proxy, Settings, TDataScan, UpdateProfileInput } from "../types";
import {
  ConfirmModal,
  LaunchBadge,
  Modal,
  ProviderBadge,
  StatusBadge,
  TagEditor,
  fmtBytes,
  fmtDate,
  fmtRelative,
  useToast,
} from "../ui";

type Tab = "overview" | "launch" | "proxy" | "tdata" | "backups" | "history" | "notes";

function maskPath(path: string, hide: boolean): string {
  if (!path) return path;
  if (!hide) return path;
  const parts = path.split(/[\\/]/).filter(Boolean);
  return parts.length > 1 ? `…\\${parts[parts.length - 1]}` : path;
}

export default function ProfileDetails({
  profileId,
  onClose,
  hideFullPaths = false,
}: {
  profileId: number;
  onClose: () => void;
  hideFullPaths?: boolean;
}) {
  const toast = useToast();
  const [p, setP] = useState<Profile | null>(null);
  const [tab, setTab] = useState<Tab>("overview");
  const [settings, setSettings] = useState<Settings | null>(null);

  const load = () => ProfileAPI.get(profileId).then(setP).catch((e) => toast.error("Load failed", errMsg(e)));
  useEffect(() => {
    load();
    SettingsAPI.get().then(setSettings).catch(() => {});
    return onEvent("profiles:changed", load);
  }, [profileId]);

  if (!p) return null;

  const tabs: [Tab, string][] = [
    ["overview", "Overview"],
    ["launch", "Launch"],
    ["proxy", "Proxy"],
    ["tdata", "TData"],
    ["backups", "Backups"],
    ["history", "History"],
    ["notes", "Notes"],
  ];

  return (
    <Modal title={`${p.code} — ${p.title}`} onClose={onClose} large>
      <div className="flex" style={{ marginBottom: 14, flexWrap: "wrap" }}>
        <StatusBadge status={p.status} />
        <ProviderBadge value={p.providerType} />
        <LaunchBadge value={p.launchability} />
        {p.running && <span className="badge cyan">● running (PID {p.pid})</span>}
        {p.isFavorite && <span className="badge amber">★ favorite</span>}
      </div>
      <div className="tabs">
        {tabs.map(([t, label]) => (
          <button key={t} className={`tab ${tab === t ? "active" : ""}`} onClick={() => setTab(t)}>
            {label}
          </button>
        ))}
      </div>
      {tab === "overview" && <Overview p={p} onChanged={load} onClose={onClose} />}
      {tab === "launch" && <LaunchTab p={p} hide={hideFullPaths} />}
      {tab === "proxy" && <ProxyTab p={p} onChanged={load} />}
      {tab === "tdata" && <TDataTab p={p} settings={settings} hide={hideFullPaths} />}
      {tab === "backups" && <BackupsTab p={p} settings={settings} />}
      {tab === "history" && <HistoryTab p={p} />}
      {tab === "notes" && <NotesTab p={p} onChanged={load} />}
    </Modal>
  );
}

/* ------------ Overview (edit) ------------ */
function Overview({ p, onChanged, onClose }: { p: Profile; onChanged: () => void; onClose: () => void }) {
  const toast = useToast();
  const [form, setForm] = useState<UpdateProfileInput>({
    title: p.title,
    displayName: p.displayName,
    username: p.username,
    phone: "",
    purpose: p.purpose,
    tags: p.tags,
    status: p.status,
    notes: p.notes,
    isFavorite: p.isFavorite,
    telegramExePath: p.telegramExePath,
  });
  const [busy, setBusy] = useState(false);
  const [archiveAsk, setArchiveAsk] = useState(false);
  const [deleteAsk, setDeleteAsk] = useState(false);
  const set = (k: keyof UpdateProfileInput, v: any) => setForm((f) => ({ ...f, [k]: v }));

  const save = async () => {
    setBusy(true);
    try {
      await ProfileAPI.update(p.id, form);
      toast.success("Profile saved");
      onChanged();
    } catch (e) {
      toast.error("Save failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div className="row">
        <div className="field">
          <label>Title *</label>
          <input type="text" value={form.title} onChange={(e) => set("title", e.target.value)} />
        </div>
        <div className="field">
          <label>Status</label>
          <select value={form.status} onChange={(e) => set("status", e.target.value as any)}>
            <option value="active">Active</option>
            <option value="needs_login">Needs login</option>
            <option value="archived">Archived</option>
          </select>
        </div>
      </div>
      <div className="row">
        <div className="field">
          <label>Telegram display name</label>
          <input type="text" value={form.displayName} onChange={(e) => set("displayName", e.target.value)} />
        </div>
        <div className="field">
          <label>Username</label>
          <input type="text" value={form.username} onChange={(e) => set("username", e.target.value)} />
        </div>
      </div>
      <div className="row">
        <div className="field">
          <label>
            Phone <span className="muted">(stored masked: {p.phoneMask || "none"})</span>
          </label>
          <input type="text" placeholder="leave blank to keep" value={form.phone} onChange={(e) => set("phone", e.target.value)} />
        </div>
        <div className="field">
          <label>Purpose</label>
          <input type="text" value={form.purpose} onChange={(e) => set("purpose", e.target.value)} />
        </div>
      </div>
      <div className="field">
        <label>Tags</label>
        <TagEditor tags={form.tags} onChange={(t) => set("tags", t)} />
      </div>
      <label className="checkbox" style={{ marginBottom: 14 }}>
        <input type="checkbox" checked={form.isFavorite} onChange={(e) => set("isFavorite", e.target.checked)} />★
        Favorite
      </label>

      <div className="kv" style={{ marginBottom: 16 }}>
        <div className="k">Created</div>
        <div className="v">{fmtDate(p.createdAt)}</div>
        <div className="k">Last opened</div>
        <div className="v">{fmtRelative(p.lastOpenedAt)}</div>
        <div className="k">Last backup</div>
        <div className="v">{fmtRelative(p.lastBackupAt)}</div>
        <div className="k">Source</div>
        <div className="v">{p.sourceNote || "—"}</div>
      </div>

      <div className="flex" style={{ justifyContent: "space-between" }}>
        <div className="flex">
          {p.status !== "archived" ? (
            <button className="btn" onClick={() => setArchiveAsk(true)}>
              ⌸ Archive
            </button>
          ) : (
            <button className="btn" onClick={() => ProfileAPI.unarchive(p.id).then(onChanged)}>
              ↥ Unarchive
            </button>
          )}
          <button className="btn danger" onClick={() => setDeleteAsk(true)}>
            Remove from list
          </button>
        </div>
        <button className="btn primary" onClick={save} disabled={busy}>
          {busy ? <span className="spin" /> : "Save changes"}
        </button>
      </div>

      {archiveAsk && (
        <ConfirmModal
          title="Archive profile"
          message={`Archive ${p.code}? No files are deleted.`}
          confirmLabel="Archive"
          onConfirm={async () => {
            try {
              await ProfileAPI.archive(p.id);
              toast.success("Archived");
              setArchiveAsk(false);
              onChanged();
            } catch (e) {
              toast.error("Archive failed", errMsg(e));
              setArchiveAsk(false);
            }
          }}
          onClose={() => setArchiveAsk(false)}
        />
      )}
      {deleteAsk && (
        <ConfirmModal
          title="Remove profile from list"
          danger
          requirePhrase={p.code}
          message={
            <>
              This removes <b>{p.code}</b> from the database only. The profile folder and tdata stay on disk at:
              <div className="path mt">{p.profilePath || "—"}</div>
            </>
          }
          confirmLabel="Remove metadata"
          onConfirm={async () => {
            try {
              await ProfileAPI.deleteMetadataOnly(p.id);
              toast.success("Removed from list", "Files left on disk.");
              onClose();
            } catch (e) {
              toast.error("Remove failed", errMsg(e));
              setDeleteAsk(false);
            }
          }}
          onClose={() => setDeleteAsk(false)}
        />
      )}
    </>
  );
}

/* ------------ Launch tab ------------ */
function LaunchTab({ p, hide = false }: { p: Profile; hide?: boolean }) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);

  const launch = async (withProxy: boolean) => {
    setBusy(true);
    try {
      const r = await LaunchAPI.launch(p.id, withProxy);
      toast.success(`Launched ${p.code}`, `PID ${r.pid}`);
      if (withProxy && r.proxyLink) {
        await SystemAPI.openProxyLink(p.proxyId!).catch(() => {});
        toast.info("Proxy link opened", "Confirm the proxy inside Telegram.");
      }
    } catch (e) {
      toast.error("Launch failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  const cmdPreview = p.profilePath ? `Telegram.exe -workdir "${maskPath(p.profilePath, hide)}"` : "—";

  return (
    <>
      {p.launchability === "not_supported" && (
        <div className="warn-box">
          <span>⚠️</span>
          <span>
            This profile is a {p.providerType === "session_file" ? "session-file artifact" : "TDLib profile"} and
            cannot be opened with Telegram Desktop.
          </span>
        </div>
      )}
      {p.launchability === "broken_path" && (
        <div className="warn-box red">
          <span>✕</span>
          <span>Profile folder not found on disk: {p.profilePath || "(empty)"}</span>
        </div>
      )}
      {p.launchability === "needs_login" && (
        <div className="warn-box info">
          <span>ℹ️</span>
          <span>No account data yet — opening will start Telegram Desktop where you can log in manually.</span>
        </div>
      )}
      <div className="kv" style={{ marginBottom: 18 }}>
        <div className="k">Command</div>
        <div className="v path">{cmdPreview}</div>
        <div className="k">Workdir</div>
        <div className="v path">{maskPath(p.profilePath, hide) || "—"}</div>
        <div className="k">Telegram.exe</div>
        <div className="v path">{maskPath(p.telegramExePath, hide) || "global setting"}</div>
        <div className="k">Currently running</div>
        <div className="v">{p.running ? `yes — PID ${p.pid}` : "no"}</div>
      </div>
      <div className="flex">
        <button className="btn primary" disabled={busy || p.running || p.launchability === "not_supported" || p.launchability === "broken_path"} onClick={() => launch(false)}>
          ▶ Open
        </button>
        <button
          className="btn"
          disabled={busy || p.running || !p.proxyId || p.launchability === "not_supported" || p.launchability === "broken_path"}
          onClick={() => launch(true)}
        >
          ⇄ Open with proxy
        </button>
        {p.running && (
          <button
            className="btn ghost"
            title="If tracking got out of sync"
            onClick={() => LaunchAPI.markClosed(p.id).then(() => toast.info("Marked as closed"))}
          >
            Mark as closed
          </button>
        )}
      </div>
      <div className="muted mt" style={{ fontSize: 12.5 }}>
        The app never opens the same profile twice at once. Login (phone, code, 2FA) always happens manually inside
        official Telegram Desktop.
      </div>
    </>
  );
}

/* ------------ Proxy tab ------------ */
function ProxyTab({ p, onChanged }: { p: Profile; onChanged: () => void }) {
  const toast = useToast();
  const [proxies, setProxies] = useState<Proxy[]>([]);
  const [sel, setSel] = useState<number | null>(p.proxyId);

  useEffect(() => {
    ProxyAPI.list().then(setProxies).catch(() => {});
  }, []);

  const assigned = proxies.find((x) => x.id === p.proxyId);

  const apply = async () => {
    try {
      await ProfileAPI.assignProxy([p.id], sel);
      toast.success("Proxy updated");
      onChanged();
    } catch (e) {
      toast.error("Assign failed", errMsg(e));
    }
  };

  const copyLink = async () => {
    if (!p.proxyId) return;
    try {
      const link = await ProxyAPI.deepLink(p.proxyId);
      await copyText(link);
      toast.success("Deep link copied", link);
    } catch (e) {
      toast.error("No deep link", errMsg(e));
    }
  };

  return (
    <>
      <div className="field">
        <label>Assigned proxy</label>
        <select value={sel ?? ""} onChange={(e) => setSel(e.target.value ? Number(e.target.value) : null)}>
          <option value="">No proxy</option>
          {proxies.map((x) => (
            <option key={x.id} value={x.id}>
              {x.name} ({x.type}) — {x.host}:{x.port}
            </option>
          ))}
        </select>
      </div>
      <div className="flex" style={{ marginBottom: 18 }}>
        <button className="btn primary" onClick={apply} disabled={sel === p.proxyId}>
          Apply
        </button>
        {assigned && assigned.type !== "http" && (
          <>
            <button className="btn" onClick={copyLink}>
              🔗 Copy deep link
            </button>
            <button
              className="btn"
              onClick={() => SystemAPI.openProxyLink(p.proxyId!).then(() => toast.info("Link opened", "Confirm inside Telegram")).catch((e) => toast.error("Open failed", errMsg(e)))}
            >
              Open link now
            </button>
          </>
        )}
      </div>
      <div className="warn-box info">
        <span>ℹ️</span>
        <span>
          Telegram Desktop has no safe CLI/config way to set a proxy per profile, and this app never edits tdata. The
          flow is: open the profile → open/copy the proxy deep link → confirm the proxy inside Telegram. If several
          instances are running, paste the link into the target window (e.g. Saved Messages) and click it there.
        </span>
      </div>
    </>
  );
}

/* ------------ TData tab ------------ */
function TDataTab({ p, settings, hide = false }: { p: Profile; settings: Settings | null; hide?: boolean }) {
  const toast = useToast();
  const [scan, setScan] = useState<TDataScan | null>(null);
  const [busy, setBusy] = useState(false);
  const [openAsk, setOpenAsk] = useState(false);

  useEffect(() => {
    TDataAPI.latestScan(p.id).then(setScan).catch(() => {});
  }, [p.id]);

  const rescan = async () => {
    setBusy(true);
    try {
      setScan(await TDataAPI.scan(p.id));
      toast.success("Scan complete");
    } catch (e) {
      toast.error("Scan failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  const storageType =
    p.providerType === "external_tdata" ? "External folder (linked)" : p.providerType === "session_file" ? "Session artifact" : "Managed storage";

  const backupOld =
    p.lastBackupAt && settings ? Date.now() - new Date(p.lastBackupAt).getTime() > settings.backupWarnDays * 86400000 : false;

  const warnings: [string, string][] = [];
  warnings.push(["⚠️", "Sensitive session data — never share this folder."]);
  if (!p.lastBackupAt) warnings.push(["⛁", "No backup yet."]);
  if (backupOld) warnings.push(["⛁", "Backup is outdated."]);
  if (p.providerType === "external_tdata") warnings.push(["🗁", "External folder — files live outside managed storage."]);
  warnings.push(["🔓", "Folder is not encrypted by this app — use BitLocker/VeraCrypt."]);
  if (p.running) warnings.push(["●", "Currently running — do not copy/backup now."]);

  return (
    <>
      <div className="kv" style={{ marginBottom: 16 }}>
        <div className="k">Storage type</div>
        <div className="v">{storageType}</div>
        <div className="k">Path</div>
        <div className="v path">{maskPath(p.tdataPath || p.sessionFilePath, hide) || "—"}</div>
        <div className="k">Detected</div>
        <div className="v">{scan ? (scan.exists ? "yes" : "not found") : "not scanned yet"}</div>
        <div className="k">Size</div>
        <div className="v">{scan?.exists ? fmtBytes(scan.sizeBytes) : "—"}</div>
        <div className="k">Files</div>
        <div className="v">{scan?.exists ? scan.fileCount : "—"}</div>
        <div className="k">Last modified</div>
        <div className="v">{scan?.lastModifiedAt ? fmtDate(scan.lastModifiedAt) : "—"}</div>
        <div className="k">Last scanned</div>
        <div className="v">{scan ? fmtDate(scan.scannedAt) : "never"}</div>
        <div className="k">Last backup</div>
        <div className="v">{fmtRelative(p.lastBackupAt)}</div>
      </div>

      {warnings.map(([icon, text], i) => (
        <div key={i} className="warn-box" style={{ marginBottom: 8, padding: "8px 12px" }}>
          <span>{icon}</span>
          <span>{text}</span>
        </div>
      ))}

      <div className="flex mt">
        <button className="btn" onClick={rescan} disabled={busy}>
          {busy ? <span className="spin" /> : "↻ Scan now"}
        </button>
        <button className="btn" onClick={() => setOpenAsk(true)}>
          🗁 Open folder
        </button>
      </div>

      {openAsk && (
        <ConfirmModal
          title="Open sensitive folder"
          message="This folder contains live Telegram session data. Don't copy, move or edit files inside it manually. Open anyway?"
          confirmLabel="Open folder"
          onConfirm={() => {
            setOpenAsk(false);
            SystemAPI.openProfileFolder(p.id).catch((e) => toast.error("Open failed", errMsg(e)));
          }}
          onClose={() => setOpenAsk(false)}
        />
      )}
    </>
  );
}

/* ------------ Backups tab ------------ */
function BackupsTab({ p, settings }: { p: Profile; settings: Settings | null }) {
  const toast = useToast();
  const [backups, setBackups] = useState<Backup[]>([]);
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [restoreOver, setRestoreOver] = useState<Backup | null>(null);

  const load = () =>
    BackupAPI.list()
      .then((all) => setBackups(all.filter((b) => b.profileId === p.id)))
      .catch(() => {});
  useEffect(() => {
    load();
    return onEvent("backups:changed", load);
  }, [p.id]);

  const backup = async () => {
    setBusy(true);
    try {
      const b = await BackupAPI.backupProfile(p.id, password);
      toast.success("Backup created", `${fmtBytes(b.sizeBytes)}, ${b.filesCount} files${b.encrypted ? ", encrypted" : ""}`);
      setPassword("");
    } catch (e) {
      toast.error("Backup failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      {p.running && (
        <div className="warn-box red">
          <span>●</span>
          <span>Profile is running — backups are blocked until Telegram is closed.</span>
        </div>
      )}
      <div className="flex" style={{ marginBottom: 16 }}>
        {settings?.encryptBackups && (
          <input
            type="password"
            placeholder="Backup password (encryption enabled)"
            style={{ maxWidth: 280 }}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        )}
        <button className="btn primary" onClick={backup} disabled={busy || p.running}>
          {busy ? <span className="spin" /> : "⛁ Backup now"}
        </button>
      </div>

      {!backups.length ? (
        <div className="empty" style={{ padding: 30 }}>
          <div className="title">No backups for this profile</div>
        </div>
      ) : (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Created</th>
                <th>Size</th>
                <th>Files</th>
                <th>Encrypted</th>
                <th className="right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {backups.map((b) => (
                <tr key={b.id}>
                  <td className="cell-sub nowrap">{fmtDate(b.createdAt)}</td>
                  <td className="cell-sub">{fmtBytes(b.sizeBytes)}</td>
                  <td className="cell-sub">{b.filesCount}</td>
                  <td>{b.encrypted ? <span className="badge green">🔒</span> : <span className="badge gray">no</span>}</td>
                  <td>
                    <div className="row-actions">
                      <button className="btn ghost sm" title="Restore OVER this profile" onClick={() => setRestoreOver(b)}>
                        ↺
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {restoreOver && (
        <RestoreOverModal
          backup={restoreOver}
          profile={p}
          onClose={() => setRestoreOver(null)}
          onDone={() => {
            setRestoreOver(null);
            load();
          }}
        />
      )}
    </>
  );
}

function RestoreOverModal({
  backup,
  profile,
  onClose,
  onDone,
}: {
  backup: Backup;
  profile: Profile;
  onClose: () => void;
  onDone: () => void;
}) {
  const toast = useToast();
  const [password, setPassword] = useState("");
  const [phrase, setPhrase] = useState("");
  const [busy, setBusy] = useState(false);

  const run = async () => {
    setBusy(true);
    try {
      await BackupAPI.restoreOver(backup.id, profile.id, phrase, password);
      toast.success("Restored", "A safety backup of the previous state was created first.");
      onDone();
    } catch (e) {
      toast.error("Restore failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      title="Restore over existing profile"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn danger" onClick={run} disabled={busy || phrase !== "RESTORE"}>
            {busy ? <span className="spin" /> : "Overwrite profile data"}
          </button>
        </>
      }
    >
      <div className="warn-box red">
        <span>⚠️</span>
        <span>
          This <b>overwrites</b> the current data of {profile.code} with the backup from {fmtDate(backup.createdAt)}.
          A safety backup of the current state is created first, but treat this as destructive.
        </span>
      </div>
      {backup.encrypted && (
        <div className="field">
          <label>Backup password</label>
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </div>
      )}
      <div className="field">
        <label>
          Type <b>RESTORE</b> to confirm
        </label>
        <input type="text" value={phrase} onChange={(e) => setPhrase(e.target.value)} autoFocus />
      </div>
    </Modal>
  );
}

/* ------------ History tab ------------ */
function HistoryTab({ p }: { p: Profile }) {
  const [items, setItems] = useState<LaunchHistoryEntry[]>([]);
  useEffect(() => {
    LaunchAPI.history(500)
      .then((all) => setItems(all.filter((h) => h.profileId === p.id).slice(0, 50)))
      .catch(() => {});
  }, [p.id]);
  if (!items.length)
    return (
      <div className="empty" style={{ padding: 30 }}>
        <div className="title">No launches recorded</div>
      </div>
    );
  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Launched</th>
            <th>Closed</th>
            <th>PID</th>
            <th>Result</th>
            <th>Error</th>
          </tr>
        </thead>
        <tbody>
          {items.map((h) => (
            <tr key={h.id}>
              <td className="cell-sub nowrap">{fmtDate(h.launchedAt)}</td>
              <td className="cell-sub nowrap">{h.closedAt ? fmtDate(h.closedAt) : "—"}</td>
              <td className="cell-sub">{h.processId ?? "—"}</td>
              <td>
                <span className={`badge ${h.result === "ok" ? "green" : "red"}`}>{h.result}</span>
              </td>
              <td className="cell-sub" style={{ userSelect: "text" }}>{h.errorMessage || "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/* ------------ Notes tab ------------ */
function NotesTab({ p, onChanged }: { p: Profile; onChanged: () => void }) {
  const toast = useToast();
  const [notes, setNotes] = useState(p.notes);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    try {
      await ProfileAPI.update(p.id, {
        title: p.title,
        displayName: p.displayName,
        username: p.username,
        phone: "",
        purpose: p.purpose,
        tags: p.tags,
        status: p.status,
        notes,
        isFavorite: p.isFavorite,
        telegramExePath: p.telegramExePath,
      });
      toast.success("Notes saved");
      onChanged();
    } catch (e) {
      toast.error("Save failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <div className="field">
        <label>Notes</label>
        <textarea style={{ minHeight: 220 }} value={notes} onChange={(e) => setNotes(e.target.value)} />
      </div>
      <div className="right">
        <button className="btn primary" onClick={save} disabled={busy}>
          {busy ? <span className="spin" /> : "Save notes"}
        </button>
      </div>
    </>
  );
}
