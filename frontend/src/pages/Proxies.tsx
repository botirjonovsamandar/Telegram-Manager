import { useEffect, useState } from "react";
import { ProxyAPI, SystemAPI, copyText, errMsg, onEvent } from "../api";
import type { Proxy, ProxyInput, ProxyType } from "../types";
import { ConfirmModal, Modal, ProxyStatusBadge, ProxyTypeBadge, fmtRelative, useToast } from "../ui";

const EMPTY: ProxyInput = {
  name: "",
  type: "socks5",
  host: "",
  port: 1080,
  username: "",
  password: "",
  secret: "",
  country: "",
  city: "",
  provider: "",
  status: "active",
  notes: "",
};

export default function Proxies() {
  const toast = useToast();
  const [proxies, setProxies] = useState<Proxy[]>([]);
  const [edit, setEdit] = useState<{ id: number | null; input: ProxyInput } | null>(null);
  const [del, setDel] = useState<Proxy | null>(null);
  const [testing, setTesting] = useState<number | null>(null);

  const load = () => ProxyAPI.list().then(setProxies).catch((e) => toast.error("Load failed", errMsg(e)));
  useEffect(() => {
    load();
    const off = onEvent("proxies:changed", load);
    return off;
  }, []);

  const test = async (p: Proxy) => {
    setTesting(p.id);
    try {
      const msg = await ProxyAPI.testTCP(p.id);
      toast.success(`${p.name}: TCP OK`, msg);
    } catch (e) {
      toast.error(`${p.name}: TCP failed`, errMsg(e));
    } finally {
      setTesting(null);
    }
  };

  const copyLink = async (p: Proxy) => {
    try {
      const link = await ProxyAPI.deepLink(p.id);
      await copyText(link);
      toast.success("Deep link copied", link);
    } catch (e) {
      toast.error("No deep link", errMsg(e));
    }
  };

  const remove = async () => {
    if (!del) return;
    try {
      await ProxyAPI.remove(del.id);
      toast.success("Proxy deleted");
      setDel(null);
    } catch (e) {
      toast.error("Delete failed", errMsg(e));
    }
  };

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Proxies</h1>
          <div className="sub">{proxies.length} proxies</div>
        </div>
        <div style={{ flex: 1 }} />
        <button className="btn primary" onClick={() => setEdit({ id: null, input: { ...EMPTY } })}>
          + Add proxy
        </button>
      </div>

      <div className="page">
        <div className="warn-box info">
          <span>ℹ️</span>
          <span>
            A TCP test only checks that the host:port is reachable. It does <b>not</b> guarantee Telegram will connect
            through this proxy. HTTP proxies are stored as metadata only (no Telegram deep link).
          </span>
        </div>

        {!proxies.length ? (
          <div className="empty">
            <div className="big">⇄</div>
            <div className="title">No proxies</div>
            <div>Add a SOCKS5 or MTProto proxy to assign it to profiles.</div>
            <button className="btn primary mt" onClick={() => setEdit({ id: null, input: { ...EMPTY } })}>
              + Add proxy
            </button>
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Type</th>
                  <th>Host:Port</th>
                  <th>Location</th>
                  <th>Status</th>
                  <th>Assigned</th>
                  <th>Last checked</th>
                  <th className="right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {proxies.map((p) => (
                  <tr key={p.id}>
                    <td className="cell-title">{p.name}</td>
                    <td>
                      <ProxyTypeBadge value={p.type} />
                    </td>
                    <td className="path nowrap">
                      {p.host}:{p.port}
                    </td>
                    <td className="cell-sub nowrap">{[p.city, p.country].filter(Boolean).join(", ") || "—"}</td>
                    <td>
                      <ProxyStatusBadge value={p.status} />
                    </td>
                    <td className="cell-sub">{p.assignedProfilesCount}</td>
                    <td className="cell-sub nowrap">{fmtRelative(p.lastCheckedAt)}</td>
                    <td>
                      <div className="row-actions">
                        <button className="btn ghost sm" title="Test TCP" disabled={testing === p.id} onClick={() => test(p)}>
                          {testing === p.id ? <span className="spin" /> : "⚡"}
                        </button>
                        {p.type !== "http" && (
                          <button className="btn ghost sm" title="Copy deep link" onClick={() => copyLink(p)}>
                            🔗
                          </button>
                        )}
                        <button
                          className="btn ghost sm"
                          title="Edit"
                          onClick={() =>
                            setEdit({
                              id: p.id,
                              input: {
                                name: p.name,
                                type: p.type,
                                host: p.host,
                                port: p.port,
                                username: p.username,
                                password: "",
                                secret: "",
                                country: p.country,
                                city: p.city,
                                provider: p.provider,
                                status: p.status,
                                notes: p.notes,
                              },
                            })
                          }
                        >
                          ✎
                        </button>
                        <button className="btn ghost sm" title="Delete" onClick={() => setDel(p)}>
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

      {edit && (
        <ProxyModal
          id={edit.id}
          input={edit.input}
          onClose={() => setEdit(null)}
          onSaved={() => {
            setEdit(null);
            load();
          }}
        />
      )}

      {del && (
        <ConfirmModal
          title="Delete proxy"
          danger
          message={
            <>
              Delete <b>{del.name}</b>? It will be unassigned from {del.assignedProfilesCount} profile(s).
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

function ProxyModal({
  id,
  input,
  onClose,
  onSaved,
}: {
  id: number | null;
  input: ProxyInput;
  onClose: () => void;
  onSaved: () => void;
}) {
  const toast = useToast();
  const [form, setForm] = useState<ProxyInput>(input);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof ProxyInput, v: any) => setForm((f) => ({ ...f, [k]: v }));

  const save = async () => {
    if (!form.host.trim()) return toast.error("Host is required");
    setBusy(true);
    try {
      if (id === null) await ProxyAPI.create(form);
      else await ProxyAPI.update(id, form);
      toast.success(id === null ? "Proxy added" : "Proxy updated");
      onSaved();
    } catch (e) {
      toast.error("Save failed", errMsg(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      title={id === null ? "Add proxy" : "Edit proxy"}
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn primary" onClick={save} disabled={busy}>
            {busy ? <span className="spin" /> : "Save"}
          </button>
        </>
      }
    >
      <div className="row">
        <div className="field">
          <label>Name</label>
          <input type="text" value={form.name} placeholder="auto from host:port" onChange={(e) => set("name", e.target.value)} />
        </div>
        <div className="field">
          <label>Type</label>
          <select value={form.type} onChange={(e) => set("type", e.target.value as ProxyType)}>
            <option value="socks5">SOCKS5</option>
            <option value="mtproto">MTProto</option>
            <option value="http">HTTP (metadata only)</option>
          </select>
        </div>
      </div>
      <div className="row">
        <div className="field" style={{ flex: 2 }}>
          <label>Host *</label>
          <input type="text" value={form.host} onChange={(e) => set("host", e.target.value)} />
        </div>
        <div className="field">
          <label>Port *</label>
          <input type="number" value={form.port} onChange={(e) => set("port", Number(e.target.value))} />
        </div>
      </div>
      {form.type !== "mtproto" && (
        <div className="row">
          <div className="field">
            <label>Username</label>
            <input type="text" value={form.username} onChange={(e) => set("username", e.target.value)} />
          </div>
          <div className="field">
            <label>Password {id !== null && <span className="muted">(blank = keep)</span>}</label>
            <input type="password" value={form.password} onChange={(e) => set("password", e.target.value)} />
          </div>
        </div>
      )}
      {form.type === "mtproto" && (
        <div className="field">
          <label>Secret {id !== null && <span className="muted">(blank = keep)</span>}</label>
          <input type="password" value={form.secret} onChange={(e) => set("secret", e.target.value)} />
        </div>
      )}
      <div className="row">
        <div className="field">
          <label>Country</label>
          <input type="text" value={form.country} onChange={(e) => set("country", e.target.value)} />
        </div>
        <div className="field">
          <label>City</label>
          <input type="text" value={form.city} onChange={(e) => set("city", e.target.value)} />
        </div>
      </div>
      <div className="row">
        <div className="field">
          <label>Provider</label>
          <input type="text" value={form.provider} onChange={(e) => set("provider", e.target.value)} />
        </div>
        <div className="field">
          <label>Status</label>
          <select value={form.status} onChange={(e) => set("status", e.target.value as any)}>
            <option value="active">Active</option>
            <option value="disabled">Disabled</option>
          </select>
        </div>
      </div>
      <div className="field">
        <label>Notes</label>
        <textarea value={form.notes} onChange={(e) => set("notes", e.target.value)} />
      </div>
      <div className="warn-box info">
        <span>🔒</span>
        <span>Passwords and MTProto secrets are encrypted at rest (Windows DPAPI) and never shown back in the UI.</span>
      </div>
    </Modal>
  );
}
