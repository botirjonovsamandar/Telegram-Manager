import { useEffect, useState } from "react";
import { BackupAPI, ProfileAPI, SystemAPI, errMsg, onEvent } from "../api";
import type { Backup, Profile } from "../types";
import { ConfirmModal, Modal, fmtBytes, fmtDate, useToast } from "../ui";

export default function Backups({ onOpenDetails }: { onOpenDetails: (id: number) => void }) {
  const toast = useToast();
  const [backups, setBackups] = useState<Backup[]>([]);
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [restore, setRestore] = useState<Backup | null>(null);
  const [del, setDel] = useState<Backup | null>(null);

  const load = () => BackupAPI.list().then(setBackups).catch((e) => toast.error("Load failed", errMsg(e)));
  useEffect(() => {
    load();
    ProfileAPI.list().then(setProfiles).catch(() => {});
    const offs = [onEvent("backups:changed", load), onEvent("backup:progress", load)];
    return () => offs.forEach((o) => o());
  }, []);

  const openFolder = async (b: Backup) => {
    const dir = b.backupPath.replace(/[\\/][^\\/]*$/, "");
    try {
      await SystemAPI.openFolder(dir);
    } catch (e) {
      toast.error("Open folder failed", errMsg(e));
    }
  };

  const remove = async () => {
    if (!del) return;
    try {
      await BackupAPI.remove(del.id);
      toast.success("Backup deleted");
      setDel(null);
    } catch (e) {
      toast.error("Delete failed", errMsg(e));
    }
  };

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Backups</h1>
          <div className="sub">{backups.length} backups</div>
        </div>
      </div>

      <div className="page">
        <div className="warn-box">
          <span>⚠️</span>
          <span>
            Backups contain sensitive Telegram session data. Anyone with these files can access the account. Store
            them on encrypted volumes (BitLocker/VeraCrypt) and never share them.
          </span>
        </div>

        {!backups.length ? (
          <div className="empty">
            <div className="big">⛁</div>
            <div className="title">No backups yet</div>
            <div>Create a backup from an account's Details → Backups tab, or via bulk actions.</div>
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Profile</th>
                  <th>Created</th>
                  <th>Size</th>
                  <th>Files</th>
                  <th>Encrypted</th>
                  <th>Status</th>
                  <th className="right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {backups.map((b) => (
                  <tr key={b.id}>
                    <td>
                      <div className="cell-title">
                        <a className="link" onClick={() => onOpenDetails(b.profileId)}>
                          {b.profileCode}
                        </a>
                      </div>
                      <div className="cell-sub">{b.profileTitle}</div>
                    </td>
                    <td className="cell-sub nowrap">{fmtDate(b.createdAt)}</td>
                    <td className="cell-sub nowrap">{fmtBytes(b.sizeBytes)}</td>
                    <td className="cell-sub">{b.filesCount}</td>
                    <td>
                      {b.encrypted ? <span className="badge green">🔒 Yes</span> : <span className="badge gray">No</span>}
                    </td>
                    <td>
                      <span className={`badge ${b.status === "ok" ? "green" : "red"}`}>{b.status}</span>
                    </td>
                    <td>
                      <div className="row-actions">
                        <button className="btn ghost sm" title="Restore to new profile" onClick={() => setRestore(b)}>
                          ↺
                        </button>
                        <button className="btn ghost sm" title="Open folder" onClick={() => openFolder(b)}>
                          🗁
                        </button>
                        <button className="btn ghost sm" title="Delete" onClick={() => setDel(b)}>
                          🗑
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {restore && <RestoreModal backup={restore} onClose={() => setRestore(null)} onDone={load} />}

      {del && (
        <ConfirmModal
          title="Delete backup"
          danger
          message={
            <>
              Permanently delete this backup file for <b>{del.profileCode}</b> from disk? This cannot be undone.
            </>
          }
          confirmLabel="Delete"
          onConfirm={remove}
          onClose={() => setDel(null)}
        />
      )}
    </>
  );
}

function RestoreModal({ backup, onClose, onDone }: { backup: Backup; onClose: () => void; onDone: () => void }) {
  const toast = useToast();
  const [title, setTitle] = useState(`${backup.profileTitle} (restored)`);
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);

  const run = async () => {
    setBusy(true);
    try {
      const p = await BackupAPI.restoreToNew(backup.id, title, password);
      toast.success(`Restored to ${p.code}`, "A brand-new managed profile was created.");
      onDone();
      onClose();
    } catch (e) {
      toast.error("Restore failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      title="Restore to new profile"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn primary" onClick={run} disabled={busy}>
            {busy ? <span className="spin" /> : "Restore"}
          </button>
        </>
      }
    >
      <div className="warn-box info">
        <span>ℹ️</span>
        <span>
          This extracts the backup into a new managed profile (a new TG_ code). Your existing profiles are untouched.
        </span>
      </div>
      <div className="field">
        <label>New profile title</label>
        <input type="text" value={title} onChange={(e) => setTitle(e.target.value)} />
      </div>
      {backup.encrypted && (
        <div className="field">
          <label>Backup password (this backup is encrypted)</label>
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </div>
      )}
    </Modal>
  );
}
