import { useEffect, useState } from "react";
import { LaunchAPI, errMsg, onEvent } from "../api";
import type { LaunchHistoryEntry } from "../types";
import { fmtDate, useToast } from "../ui";

export default function LaunchHistory({ onOpenDetails }: { onOpenDetails: (id: number) => void }) {
  const toast = useToast();
  const [items, setItems] = useState<LaunchHistoryEntry[]>([]);

  const load = () => LaunchAPI.history(300).then(setItems).catch((e) => toast.error("Load failed", errMsg(e)));
  useEffect(() => {
    load();
    return onEvent("profiles:changed", load);
  }, []);

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Launch history</h1>
          <div className="sub">last {items.length} launches</div>
        </div>
        <div style={{ flex: 1 }} />
        <button className="btn" onClick={load}>
          ↻ Refresh
        </button>
      </div>

      <div className="page">
        {!items.length ? (
          <div className="empty">
            <div className="big">▶</div>
            <div className="title">No launches yet</div>
            <div>Open an account from the Accounts page and it will appear here.</div>
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Profile</th>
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
                    <td>
                      <a className="link cell-title" onClick={() => onOpenDetails(h.profileId)}>
                        {h.profileCode}
                      </a>
                      <div className="cell-sub">{h.profileTitle}</div>
                    </td>
                    <td className="cell-sub nowrap">{fmtDate(h.launchedAt)}</td>
                    <td className="cell-sub nowrap">{h.closedAt ? fmtDate(h.closedAt) : h.result === "ok" ? "still open / unknown" : "—"}</td>
                    <td className="cell-sub">{h.processId ?? "—"}</td>
                    <td>
                      <span className={`badge ${h.result === "ok" ? "green" : "red"}`}>{h.result}</span>
                    </td>
                    <td className="cell-sub" style={{ maxWidth: 360, userSelect: "text" }}>
                      {h.errorMessage || "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </>
  );
}
