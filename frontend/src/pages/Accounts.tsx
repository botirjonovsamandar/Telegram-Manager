import { useEffect, useMemo, useRef, useState } from "react";
import { BackupAPI, LaunchAPI, ProfileAPI, ProxyAPI, SettingsAPI, SystemAPI, copyText, errMsg, onEvent } from "../api";
import type { BatchProgress, Profile, ProfileStatus, Proxy, Settings } from "../types";
import {
  ConfirmModal,
  LaunchBadge,
  Modal,
  ProviderBadge,
  StatusBadge,
  fmtRelative,
  useToast,
} from "../ui";
import AddAccountModal from "../components/AddAccountModal";
import BatchProgressModal, { BatchLine } from "../components/BatchProgressModal";

export default function Accounts({ onOpenDetails }: { onOpenDetails: (id: number) => void }) {
  const toast = useToast();
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [proxies, setProxies] = useState<Proxy[]>([]);
  const [allTags, setAllTags] = useState<string[]>([]);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [query, setQuery] = useState("");
  const [tagFilter, setTagFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<ProfileStatus | "">("");
  const [favOnly, setFavOnly] = useState(false);
  const [selected, setSelected] = useState<Set<number>>(new Set());
  const [showAdd, setShowAdd] = useState(false);
  const [loading, setLoading] = useState(true);

  // batch launch state
  const [batch, setBatch] = useState<{ lines: BatchLine[]; index: number; total: number; done: boolean } | null>(null);
  const batchCodes = useRef<Map<number, string>>(new Map());

  // confirm + assign-proxy modals
  const [confirmOpen, setConfirmOpen] = useState<{ ids: number[]; withProxy: boolean } | null>(null);
  const [assignProxyFor, setAssignProxyFor] = useState<number[] | null>(null);
  const [archiveConfirm, setArchiveConfirm] = useState<number[] | null>(null);

  const load = async () => {
    try {
      const [p, px, tags] = await Promise.all([ProfileAPI.list(), ProxyAPI.list(), ProfileAPI.listTags()]);
      setProfiles(p);
      setProxies(px);
      setAllTags(tags);
    } catch (e) {
      toast.error("Failed to load accounts", errMsg(e));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    SettingsAPI.get().then(setSettings).catch(() => {});
    const off = onEvent("profiles:changed", load);
    const offB = onEvent<BatchProgress>("launch:progress", (p) => {
      setBatch((prev) => {
        const lines = prev ? [...prev.lines] : [];
        if (!p.done) {
          lines.push({
            code: p.current.code || batchCodes.current.get(p.current.profileId) || "?",
            ok: p.current.ok,
            message: p.current.ok ? (p.current.proxyLink ? "launched · proxy link ready" : "launched") : p.current.error,
          });
          if (p.current.ok && p.current.proxyLink) {
            // best-effort open proxy link for this profile's assigned proxy
            SystemAPI.openProxyLinkForProfile(p.current.profileId).catch(() => {});
          }
        }
        return { lines, index: p.index, total: p.total, done: p.done };
      });
    });
    return () => {
      off();
      offB();
    };
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return profiles.filter((p) => {
      if (statusFilter && p.status !== statusFilter) return false;
      if (tagFilter && !p.tags.some((t) => t.toLowerCase() === tagFilter.toLowerCase())) return false;
      if (favOnly && !p.isFavorite) return false;
      if (q) {
        const hay = [p.code, p.title, p.displayName, p.username, p.phoneMask, p.notes, ...p.tags]
          .join(" ")
          .toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }, [profiles, query, tagFilter, statusFilter, favOnly]);

  const allSelected = filtered.length > 0 && filtered.every((p) => selected.has(p.id));
  const toggleAll = () => {
    setSelected((s) => {
      const n = new Set(s);
      if (allSelected) filtered.forEach((p) => n.delete(p.id));
      else filtered.forEach((p) => n.add(p.id));
      return n;
    });
  };
  const toggle = (id: number) =>
    setSelected((s) => {
      const n = new Set(s);
      n.has(id) ? n.delete(id) : n.add(id);
      return n;
    });

  const selectedProfiles = profiles.filter((p) => selected.has(p.id));

  // --- single launch ---
  const launchOne = async (p: Profile, withProxy: boolean) => {
    try {
      const r = await LaunchAPI.launch(p.id, withProxy);
      toast.success(`Launched ${p.code}`, `PID ${r.pid}`);
      if (withProxy && r.proxyLink) {
        await SystemAPI.openProxyLinkForProfile(p.id).catch(() => {});
        toast.info("Proxy link opened", "Confirm the proxy inside Telegram.");
      }
    } catch (e) {
      toast.error(`Could not launch ${p.code}`, errMsg(e));
    }
  };

  // --- batch launch ---
  const startBatch = async (ids: number[], withProxy: boolean) => {
    batchCodes.current = new Map(profiles.map((p) => [p.id, p.code]));
    setBatch({ lines: [], index: 0, total: ids.length, done: false });
    try {
      await LaunchAPI.launchBatch(ids, withProxy);
    } catch (e) {
      setBatch(null);
      toast.error("Batch launch refused", errMsg(e));
    }
  };

  const requestBatch = (ids: number[], withProxy: boolean) => {
    const launchable = profiles.filter((p) => ids.includes(p.id) && p.launchability !== "not_supported" && !p.running);
    if (!launchable.length) return toast.error("Nothing to open", "Selected profiles are not launchable or already running.");
    setConfirmOpen({ ids: launchable.map((p) => p.id), withProxy });
  };

  const openByTag = (tag: string) => {
    const ids = profiles.filter((p) => p.tags.some((t) => t.toLowerCase() === tag.toLowerCase())).map((p) => p.id);
    requestBatch(ids, false);
  };

  const bulkBackup = async () => {
    const ids = selectedProfiles.filter((p) => !p.running).map((p) => p.id);
    if (!ids.length) return toast.error("Nothing to back up", "Selected profiles are running or empty.");
    if (settings?.encryptBackups) {
      toast.error("Encryption enabled", "Use the Backups page / Details to enter a password for encrypted backups.");
      return;
    }
    try {
      const n = await BackupAPI.backupBatch(ids, "");
      toast.info(`Backing up ${n} profiles`, "Watch the Backups page for results.");
    } catch (e) {
      toast.error("Backup failed", errMsg(e));
    }
  };

  const doArchive = async (ids: number[]) => {
    let ok = 0;
    for (const id of ids) {
      try {
        await ProfileAPI.archive(id);
        ok++;
      } catch (e) {
        toast.error("Archive failed", errMsg(e));
      }
    }
    if (ok) toast.success(`Archived ${ok} profile(s)`);
    setSelected(new Set());
    setArchiveConfirm(null);
  };

  const assignProxy = async (ids: number[], proxyId: number | null) => {
    try {
      await ProfileAPI.assignProxy(ids, proxyId);
      toast.success("Proxy assigned", `${ids.length} profile(s) updated`);
      setAssignProxyFor(null);
      setSelected(new Set());
    } catch (e) {
      toast.error("Assign failed", errMsg(e));
    }
  };

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Accounts</h1>
          <div className="sub">{profiles.length} profiles</div>
        </div>
        <div className="searchbar">
          <span className="ico">⌕</span>
          <input
            type="text"
            placeholder="Search code, title, username, phone, tags…"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </div>
        <button className="btn primary" onClick={() => setShowAdd(true)}>
          + Add account
        </button>
      </div>

      <div className="page">
        <div className="toolbar">
          <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value as any)} style={{ width: 160 }}>
            <option value="">All statuses</option>
            <option value="active">Active</option>
            <option value="needs_login">Needs login</option>
            <option value="archived">Archived</option>
          </select>
          <select value={tagFilter} onChange={(e) => setTagFilter(e.target.value)} style={{ width: 160 }}>
            <option value="">All tags</option>
            {allTags.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
          <label className="checkbox">
            <input type="checkbox" checked={favOnly} onChange={(e) => setFavOnly(e.target.checked)} />
            ★ Favorites
          </label>
          <div className="spacer" />
          {tagFilter && (
            <button className="btn sm" onClick={() => openByTag(tagFilter)}>
              ▶ Open all “{tagFilter}”
            </button>
          )}
          <button
            className="btn sm"
            onClick={() => requestBatch(profiles.filter((p) => p.isFavorite).map((p) => p.id), false)}
          >
            ★ Open favorites
          </button>
        </div>

        {selected.size > 0 && (
          <div className="bulkbar">
            <b>{selected.size} selected</b>
            <button className="btn sm" onClick={() => requestBatch([...selected], false)}>
              ▶ Open
            </button>
            <button className="btn sm" onClick={() => requestBatch([...selected], true)}>
              ▶ Open with proxy
            </button>
            <button className="btn sm" onClick={bulkBackup}>
              ⛁ Backup
            </button>
            <button className="btn sm" onClick={() => setAssignProxyFor([...selected])}>
              ⇄ Assign proxy
            </button>
            <button className="btn sm" onClick={() => setArchiveConfirm([...selected])}>
              ⌸ Archive
            </button>
            <div className="spacer" />
            <button className="btn ghost sm" onClick={() => setSelected(new Set())}>
              Clear
            </button>
          </div>
        )}

        {loading ? (
          <div className="empty">
            <span className="spin" /> Loading…
          </div>
        ) : !profiles.length ? (
          <div className="empty">
            <div className="big">☰</div>
            <div className="title">No accounts yet</div>
            <div>Add your first account by phone, or import an existing Telegram Desktop profile.</div>
            <button className="btn primary mt" onClick={() => setShowAdd(true)}>
              + Add account
            </button>
          </div>
        ) : !filtered.length ? (
          <div className="empty">
            <div className="big">⌕</div>
            <div className="title">No matches</div>
            <div>Try a different search or filter.</div>
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th className="checkbox-cell">
                    <input type="checkbox" checked={allSelected} onChange={toggleAll} />
                  </th>
                  <th>Code</th>
                  <th>Account</th>
                  <th>Phone</th>
                  <th>Tags</th>
                  <th>Status</th>
                  <th>Provider</th>
                  <th>Launch</th>
                  <th>Proxy</th>
                  <th>Last opened</th>
                  <th className="right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((p) => (
                  <tr key={p.id} className={selected.has(p.id) ? "selected" : ""}>
                    <td className="checkbox-cell">
                      <input type="checkbox" checked={selected.has(p.id)} onChange={() => toggle(p.id)} />
                    </td>
                    <td className="cell-code">
                      {p.isFavorite && <span style={{ color: "var(--amber)" }}>★ </span>}
                      {p.code}
                      {p.running && <span className="badge cyan" style={{ marginLeft: 6 }}>● running</span>}
                    </td>
                    <td>
                      <div className="cell-title">
                        <a className="link" onClick={() => onOpenDetails(p.id)}>
                          {p.title}
                        </a>
                      </div>
                      {(p.displayName || p.username) && (
                        <div className="cell-sub">
                          {p.displayName}
                          {p.username && ` · @${p.username}`}
                        </div>
                      )}
                    </td>
                    <td className="cell-sub nowrap">{p.phoneMask || "—"}</td>
                    <td>
                      <div className="chips">
                        {p.tags.slice(0, 3).map((t) => (
                          <span key={t} className="chip">
                            {t}
                          </span>
                        ))}
                        {p.tags.length > 3 && <span className="chip">+{p.tags.length - 3}</span>}
                      </div>
                    </td>
                    <td>
                      <StatusBadge status={p.status} />
                    </td>
                    <td>
                      <ProviderBadge value={p.providerType} />
                    </td>
                    <td>
                      <LaunchBadge value={p.launchability} />
                    </td>
                    <td className="cell-sub nowrap">{p.proxyName || "—"}</td>
                    <td className="cell-sub nowrap">{fmtRelative(p.lastOpenedAt)}</td>
                    <td>
                      <div className="row-actions">
                        <button
                          className="btn ghost sm"
                          title="Open"
                          disabled={p.launchability === "not_supported" || p.running}
                          onClick={() => launchOne(p, false)}
                        >
                          ▶
                        </button>
                        <button
                          className="btn ghost sm"
                          title="Open with proxy"
                          disabled={p.launchability === "not_supported" || p.running || !p.proxyId}
                          onClick={() => launchOne(p, true)}
                        >
                          ⇄
                        </button>
                        <button className="btn ghost sm" title="Open folder" onClick={() => SystemAPI.openProfileFolder(p.id).catch((e) => toast.error("Open folder", errMsg(e)))}>
                          🗁
                        </button>
                        <button className="btn ghost sm" title="Details" onClick={() => onOpenDetails(p.id)}>
                          ⋯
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

      {showAdd && <AddAccountModal onClose={() => setShowAdd(false)} onCreated={load} />}

      {confirmOpen && (
        <ConfirmModal
          title="Open Telegram profiles"
          message={
            <>
              You are about to open <b>{confirmOpen.ids.length}</b> Telegram profile(s)
              {confirmOpen.withProxy ? ", each with its assigned proxy link" : ""}. They launch sequentially with the
              configured delay to protect your CPU/RAM.
            </>
          }
          confirmLabel={`Open ${confirmOpen.ids.length}`}
          onConfirm={() => {
            const { ids, withProxy } = confirmOpen;
            setConfirmOpen(null);
            startBatch(ids, withProxy);
          }}
          onClose={() => setConfirmOpen(null)}
        />
      )}

      {batch && (
        <BatchProgressModal
          title="Opening profiles"
          lines={batch.lines}
          index={batch.index}
          total={batch.total}
          done={batch.done}
          onClose={() => setBatch(null)}
        />
      )}

      {assignProxyFor && (
        <AssignProxyModal
          proxies={proxies}
          count={assignProxyFor.length}
          onClose={() => setAssignProxyFor(null)}
          onAssign={(pid) => assignProxy(assignProxyFor, pid)}
        />
      )}

      {archiveConfirm && (
        <ConfirmModal
          title="Archive profiles"
          message={`Archive ${archiveConfirm.length} profile(s)? No data is deleted — they are just hidden from the active list.`}
          confirmLabel="Archive"
          onConfirm={() => doArchive(archiveConfirm)}
          onClose={() => setArchiveConfirm(null)}
        />
      )}
    </>
  );
}

function AssignProxyModal({
  proxies,
  count,
  onClose,
  onAssign,
}: {
  proxies: Proxy[];
  count: number;
  onClose: () => void;
  onAssign: (proxyId: number | null) => void;
}) {
  const [proxyId, setProxyId] = useState<number | null>(null);
  return (
    <Modal
      title={`Assign proxy to ${count} profile(s)`}
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose}>
            Cancel
          </button>
          <button className="btn primary" onClick={() => onAssign(proxyId)}>
            Assign
          </button>
        </>
      }
    >
      <div className="field">
        <label>Proxy</label>
        <select value={proxyId ?? ""} onChange={(e) => setProxyId(e.target.value ? Number(e.target.value) : null)}>
          <option value="">No proxy (clear)</option>
          {proxies.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} ({p.type}) — {p.host}:{p.port}
            </option>
          ))}
        </select>
      </div>
      <div className="warn-box info">
        <span>ℹ️</span>
        <span>
          Assigning a proxy stores it as metadata. To actually use it, open the profile with “Open with proxy” — the
          app launches Telegram and opens the proxy deep link, which you confirm inside Telegram.
        </span>
      </div>
    </Modal>
  );
}
