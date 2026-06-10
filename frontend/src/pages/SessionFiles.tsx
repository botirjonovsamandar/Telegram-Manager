import { useEffect, useState } from "react";
import { SessionFileAPI, SystemAPI, errMsg, onEvent } from "../api";
import type { Profile } from "../types";
import { LaunchBadge, StatusBadge, fmtDate, useToast } from "../ui";

export default function SessionFiles({ onOpenDetails }: { onOpenDetails: (id: number) => void }) {
  const toast = useToast();
  const [items, setItems] = useState<Profile[]>([]);

  const load = () => SessionFileAPI.list().then(setItems).catch((e) => toast.error("Load failed", errMsg(e)));
  useEffect(() => {
    load();
    return onEvent("profiles:changed", load);
  }, []);

  return (
    <>
      <div className="topbar">
        <div>
          <h1>Session files</h1>
          <div className="sub">{items.length} stored artifacts</div>
        </div>
      </div>

      <div className="page">
        <div className="warn-box">
          <span>⚠️</span>
          <span>
            Session files are stored here as <b>inventory artifacts you own</b>. Telegram Desktop cannot open
            third-party session files, so these profiles are marked “Not supported” for launch. This app never
            extracts keys or converts session formats. A future official-TDLib provider may add support for some
            formats.
          </span>
        </div>

        {!items.length ? (
          <div className="empty">
            <div className="big">▤</div>
            <div className="title">No session files</div>
            <div>Import one via Accounts → Add account → Import session file.</div>
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Code</th>
                  <th>Title</th>
                  <th>File</th>
                  <th>Status</th>
                  <th>Launchability</th>
                  <th>Imported</th>
                  <th className="right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {items.map((p) => (
                  <tr key={p.id}>
                    <td className="cell-code">{p.code}</td>
                    <td>
                      <a className="link cell-title" onClick={() => onOpenDetails(p.id)}>
                        {p.title}
                      </a>
                    </td>
                    <td className="path">{p.sessionFilePath.split(/[\\/]/).pop()}</td>
                    <td>
                      <StatusBadge status={p.status} />
                    </td>
                    <td>
                      <LaunchBadge value={p.launchability} />
                    </td>
                    <td className="cell-sub nowrap">{fmtDate(p.importedAt)}</td>
                    <td>
                      <div className="row-actions">
                        <button
                          className="btn ghost sm"
                          title="Open folder"
                          onClick={() => SystemAPI.openProfileFolder(p.id).catch((e) => toast.error("Open folder", errMsg(e)))}
                        >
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
    </>
  );
}
