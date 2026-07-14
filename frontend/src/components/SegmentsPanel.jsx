import { useEffect, useState } from "react";
import { getSessionSegments, restoreSegments } from "../api";

function formatTime(seconds) {
  const m = Math.floor(seconds / 60);
  const s = (seconds % 60).toFixed(1);
  return `${m}:${s.padStart(4, "0")}`;
}

export default function SegmentsPanel({ sessionId, onClose, onRestored }) {
  const [table, setTable] = useState(null);
  const [error, setError] = useState("");
  const [restoringId, setRestoringId] = useState(null);

  function loadTable() {
    return getSessionSegments(sessionId)
      .then(setTable)
      .catch((e) => setError(e.message));
  }

  useEffect(() => {
    loadTable();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sessionId]);

  async function handleRestore(segmentId) {
    setRestoringId(segmentId);
    setError("");
    try {
      const res = await restoreSegments(sessionId, [segmentId]);
      onRestored?.(res);
      await loadTable();
    } catch (e) {
      setError(e.message);
    } finally {
      setRestoringId(null);
    }
  }

  return (
    <div className="segments-overlay" onClick={onClose}>
      <div className="segments-modal" onClick={(e) => e.stopPropagation()}>
        <div className="segments-header">
          <h2>Extracted data (ASR + vision)</h2>
          <button className="segments-close" onClick={onClose}>×</button>
        </div>

        {error && <p className="segments-error">{error}</p>}

        {table && (
          <>
            <div className="segments-meta">
              <span>Duration: {table.duration.toFixed(1)}s</span>
              <span>{table.segments.length} segment(s)</span>
              <span className={table.meta.asr_mock ? "mock" : "real"}>
                Transcript: {table.meta.asr_mock ? "not available (no audio/speech, or ASR not wired up)" : "real ASR"}
              </span>
              <span className={table.meta.vision_mock ? "mock" : "real"}>
                Visuals: {table.meta.vision_mock ? "mock/placeholder" : "real vision"}
              </span>
            </div>

            <div className="segments-table-wrap">
              <table className="segments-table">
                <thead>
                  <tr>
                    <th>#</th>
                    <th>Time</th>
                    <th>Transcript</th>
                    <th>Visual caption</th>
                    <th>Tags</th>
                    <th>Flags</th>
                    <th>Status</th>
                  </tr>
                </thead>
                <tbody>
                  {table.segments.map((s) => {
                    const isTrimmed = (table.excluded_segment_ids || []).includes(s.id);
                    return (
                      <tr key={s.id} className={isTrimmed ? "segments-row-trimmed" : undefined}>
                        <td>{s.id}</td>
                        <td>
                          {formatTime(s.start)}–{formatTime(s.end)}
                        </td>
                        <td>
                          {s.transcript || (
                            <em>{table.meta.asr_mock ? "(no transcript)" : "(silence)"}</em>
                          )}
                        </td>
                        <td>{s.visual_caption}</td>
                        <td>{(s.visual_tags || []).join(", ")}</td>
                        <td>
                          {s.is_silence && <span className="segments-flag">silence</span>}
                          {s.filler_words?.length > 0 && (
                            <span className="segments-flag">filler: {s.filler_words.join(" ")}</span>
                          )}
                          {s.scene_type && s.scene_type !== "unknown" && (
                            <span className="segments-flag">{s.scene_type}</span>
                          )}
                        </td>
                        <td>
                          {isTrimmed ? (
                            <>
                              <span className="segments-status segments-status-trimmed">Trimmed</span>
                              <button
                                className="segments-restore-btn"
                                disabled={restoringId === s.id}
                                onClick={() => handleRestore(s.id)}
                              >
                                {restoringId === s.id ? "Restoring…" : "Restore"}
                              </button>
                            </>
                          ) : (
                            <span className="segments-status segments-status-kept">Kept</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </>
        )}
      </div>
    </div>
  );
}
