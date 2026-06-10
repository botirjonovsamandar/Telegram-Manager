import { useEffect, useState } from "react";
import { LaunchAPI, ProfileAPI, ProxyAPI, SessionFileAPI, SystemAPI, TDataAPI, errMsg } from "../api";
import type { Proxy, SessionFormatInfo, TDataValidation } from "../types";
import { Modal, TagEditor, fmtBytes, useToast } from "../ui";

type Tab = "phone" | "tdata" | "session";

export default function AddAccountModal({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const [tab, setTab] = useState<Tab>("phone");
  const [proxies, setProxies] = useState<Proxy[]>([]);
  useEffect(() => {
    ProxyAPI.list().then(setProxies).catch(() => {});
  }, []);

  return (
    <Modal title="Add account" onClose={onClose} large>
      <div className="tabs">
        <button className={`tab ${tab === "phone" ? "active" : ""}`} onClick={() => setTab("phone")}>
          By phone
        </button>
        <button className={`tab ${tab === "tdata" ? "active" : ""}`} onClick={() => setTab("tdata")}>
          Import TData
        </button>
        <button className={`tab ${tab === "session" ? "active" : ""}`} onClick={() => setTab("session")}>
          Import session file
        </button>
      </div>
      {tab === "phone" && <ByPhone proxies={proxies} onClose={onClose} onCreated={onCreated} />}
      {tab === "tdata" && <ImportTData proxies={proxies} onClose={onClose} onCreated={onCreated} />}
      {tab === "session" && <ImportSession onClose={onClose} onCreated={onCreated} />}
    </Modal>
  );
}

function ProxySelect({ value, onChange, proxies }: { value: number | null; onChange: (v: number | null) => void; proxies: Proxy[] }) {
  return (
    <select value={value ?? ""} onChange={(e) => onChange(e.target.value ? Number(e.target.value) : null)}>
      <option value="">No proxy</option>
      {proxies.map((p) => (
        <option key={p.id} value={p.id}>
          {p.name} ({p.type})
        </option>
      ))}
    </select>
  );
}

function ByPhone({ proxies, onClose, onCreated }: { proxies: Proxy[]; onClose: () => void; onCreated: () => void }) {
  const toast = useToast();
  const [phone, setPhone] = useState("");
  const [title, setTitle] = useState("");
  const [tags, setTags] = useState<string[]>([]);
  const [proxyId, setProxyId] = useState<number | null>(null);
  const [notes, setNotes] = useState("");
  const [busy, setBusy] = useState(false);
  const [launch, setLaunch] = useState(true);

  const submit = async () => {
    if (!title.trim()) return toast.error("Title is required");
    setBusy(true);
    try {
      const p = await ProfileAPI.createByPhone({ phone, title, tags, proxyId, notes });
      toast.success(`Created ${p.code}`, "Profile folder ready.");
      onCreated();
      if (launch) {
        try {
          await LaunchAPI.launch(p.id, false);
          toast.info("Telegram opened", "Complete the login in the official Telegram Desktop window.");
        } catch (e) {
          toast.error("Launch failed", errMsg(e));
        }
      }
      onClose();
    } catch (e) {
      toast.error("Could not create profile", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div className="warn-box info">
        <span>ℹ️</span>
        <span>
          This creates an isolated profile folder and opens official Telegram Desktop with it. You log in yourself
          (number, code, 2FA) inside Telegram — this app never handles codes, 2FA, or login automation.
        </span>
      </div>
      <div className="row">
        <div className="field">
          <label>Phone number (optional, stored masked)</label>
          <input type="text" placeholder="+1 555 000 0000" value={phone} onChange={(e) => setPhone(e.target.value)} />
        </div>
        <div className="field">
          <label>Title *</label>
          <input type="text" placeholder="e.g. Work account" value={title} onChange={(e) => setTitle(e.target.value)} autoFocus />
        </div>
      </div>
      <div className="field">
        <label>Tags</label>
        <TagEditor tags={tags} onChange={setTags} />
      </div>
      <div className="field">
        <label>Proxy</label>
        <ProxySelect value={proxyId} onChange={setProxyId} proxies={proxies} />
      </div>
      <div className="field">
        <label>Notes</label>
        <textarea value={notes} onChange={(e) => setNotes(e.target.value)} />
      </div>
      <label className="checkbox">
        <input type="checkbox" checked={launch} onChange={(e) => setLaunch(e.target.checked)} />
        Open Telegram for login right after creating
      </label>
      <div className="modal-foot" style={{ margin: "18px -22px -20px", padding: "15px 22px" }}>
        <button className="btn ghost" onClick={onClose} disabled={busy}>
          Cancel
        </button>
        <button className="btn primary" onClick={submit} disabled={busy}>
          {busy ? <span className="spin" /> : "Create profile"}
        </button>
      </div>
    </>
  );
}

function ImportTData({ proxies, onClose, onCreated }: { proxies: Proxy[]; onClose: () => void; onCreated: () => void }) {
  const toast = useToast();
  const [path, setPath] = useState("");
  const [title, setTitle] = useState("");
  const [tags, setTags] = useState<string[]>([]);
  const [proxyId, setProxyId] = useState<number | null>(null);
  const [notes, setNotes] = useState("");
  const [mode, setMode] = useState<"link" | "copy" | "move">("copy");
  const [validation, setValidation] = useState<TDataValidation | null>(null);
  const [busy, setBusy] = useState(false);

  const pick = async () => {
    try {
      const dir = await SystemAPI.selectDirectory("Select a Telegram Desktop profile or tdata folder");
      if (!dir) return;
      setPath(dir);
      const v = await TDataAPI.validatePath(dir);
      setValidation(v);
      if (v.valid && !title) setTitle(dir.split(/[\\/]/).filter(Boolean).pop() || "Imported");
    } catch (e) {
      toast.error("Folder check failed", errMsg(e));
    }
  };

  const submit = async () => {
    if (!title.trim()) return toast.error("Title is required");
    if (!validation?.valid) return toast.error("Select a valid Telegram Desktop folder first");
    setBusy(true);
    try {
      const p = await ProfileAPI.importTData({ sourcePath: path, title, tags, proxyId, notes, mode });
      toast.success(`Imported ${p.code}`, mode === "move" ? "A safety backup was made before moving." : undefined);
      onCreated();
      onClose();
    } catch (e) {
      toast.error("Import failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div className="warn-box">
        <span>⚠️</span>
        <span>
          tdata is sensitive session data. This app treats it as an opaque folder — it never decrypts it, reads
          secrets, or converts it. Structure is checked by file names only.
        </span>
      </div>
      <div className="field">
        <label>Telegram Desktop profile / tdata folder</label>
        <div className="inline-input">
          <input type="text" value={path} placeholder="Click Browse…" onChange={(e) => setPath(e.target.value)} />
          <button className="btn" onClick={pick} type="button">
            Browse…
          </button>
        </div>
      </div>
      {validation && (
        <div className={`warn-box ${validation.valid ? "info" : "red"}`}>
          <span>{validation.valid ? "✓" : "✕"}</span>
          {validation.valid ? (
            <span>
              Valid Telegram Desktop data — {validation.loggedIn ? "appears logged in" : "no account data detected (may need login)"}.{" "}
              {fmtBytes(validation.sizeBytes)}, {validation.fileCount} files.
            </span>
          ) : (
            <span>{validation.reason}</span>
          )}
        </div>
      )}
      <div className="row">
        <div className="field">
          <label>Title *</label>
          <input type="text" value={title} onChange={(e) => setTitle(e.target.value)} />
        </div>
        <div className="field">
          <label>Import mode</label>
          <select value={mode} onChange={(e) => setMode(e.target.value as any)}>
            <option value="link">Link external folder (keep in place)</option>
            <option value="copy">Copy into managed storage</option>
            <option value="move">Move into managed storage (safety backup first)</option>
          </select>
        </div>
      </div>
      <div className="field">
        <label>Tags</label>
        <TagEditor tags={tags} onChange={setTags} />
      </div>
      <div className="field">
        <label>Proxy</label>
        <ProxySelect value={proxyId} onChange={setProxyId} proxies={proxies} />
      </div>
      <div className="field">
        <label>Notes</label>
        <textarea value={notes} onChange={(e) => setNotes(e.target.value)} />
      </div>
      <div className="modal-foot" style={{ margin: "18px -22px -20px", padding: "15px 22px" }}>
        <button className="btn ghost" onClick={onClose} disabled={busy}>
          Cancel
        </button>
        <button className="btn primary" onClick={submit} disabled={busy || !validation?.valid}>
          {busy ? <span className="spin" /> : "Import profile"}
        </button>
      </div>
    </>
  );
}

function ImportSession({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const toast = useToast();
  const [path, setPath] = useState("");
  const [title, setTitle] = useState("");
  const [tags, setTags] = useState<string[]>([]);
  const [notes, setNotes] = useState("");
  const [info, setInfo] = useState<SessionFormatInfo | null>(null);
  const [busy, setBusy] = useState(false);

  const pick = async () => {
    try {
      const f = await SystemAPI.selectFile("Select a session file you own");
      if (!f) return;
      setPath(f);
      setInfo(await SessionFileAPI.validate(f));
      if (!title) setTitle(f.split(/[\\/]/).filter(Boolean).pop() || "Session");
    } catch (e) {
      toast.error("File check failed", errMsg(e));
    }
  };

  const submit = async () => {
    if (!title.trim()) return toast.error("Title is required");
    if (!path) return toast.error("Select a session file first");
    setBusy(true);
    try {
      const p = await SessionFileAPI.importFile({ sourcePath: path, title, tags, notes });
      toast.success(`Imported ${p.code}`, "Stored as an inventory artifact (not launchable via Telegram Desktop).");
      onCreated();
      onClose();
    } catch (e) {
      toast.error("Import failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div className="warn-box">
        <span>⚠️</span>
        <span>
          Session files are sensitive. This app only imports files <b>you own</b>. It does not extract keys, convert
          formats, or steal sessions. Unsupported session files are stored as metadata/artifact and may not be
          launchable via Telegram Desktop.
        </span>
      </div>
      <div className="field">
        <label>Session file</label>
        <div className="inline-input">
          <input type="text" value={path} placeholder="Click Browse…" onChange={(e) => setPath(e.target.value)} />
          <button className="btn" onClick={pick} type="button">
            Browse…
          </button>
        </div>
      </div>
      {info && (
        <div className="warn-box info">
          <span>ℹ️</span>
          <span>
            <b>Format:</b> {info.format} — {info.description}
            <br />
            <b>Launchable via Telegram Desktop:</b> {info.launchable ? "yes" : "no"} · {fmtBytes(info.sizeBytes)}
          </span>
        </div>
      )}
      <div className="field">
        <label>Title *</label>
        <input type="text" value={title} onChange={(e) => setTitle(e.target.value)} />
      </div>
      <div className="field">
        <label>Tags</label>
        <TagEditor tags={tags} onChange={setTags} />
      </div>
      <div className="field">
        <label>Notes</label>
        <textarea value={notes} onChange={(e) => setNotes(e.target.value)} />
      </div>
      <div className="modal-foot" style={{ margin: "18px -22px -20px", padding: "15px 22px" }}>
        <button className="btn ghost" onClick={onClose} disabled={busy}>
          Cancel
        </button>
        <button className="btn primary" onClick={submit} disabled={busy}>
          {busy ? <span className="spin" /> : "Import session file"}
        </button>
      </div>
    </>
  );
}
