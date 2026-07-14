const API_BASE = import.meta.env.VITE_API_BASE_URL || "http://127.0.0.1:8000";

export async function uploadVideo(file) {
  const form = new FormData();
  form.append("video", file);
  const res = await fetch(`${API_BASE}/api/upload`, { method: "POST", body: form });
  if (!res.ok) throw new Error((await res.json()).error || "upload failed");
  return res.json(); // { session_id }
}

export async function getSessionStatus(sessionId) {
  const res = await fetch(`${API_BASE}/api/session/${sessionId}/status`);
  if (!res.ok) throw new Error((await res.json()).error || "status check failed");
  return res.json(); // { status, error }
}

export async function sendChatMessage(sessionId, message) {
  const res = await fetch(`${API_BASE}/api/chat`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ session_id: sessionId, message }),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "chat failed");
  return data; // { reply, warnings, output_video, mock_notice }
}

export async function getSessionSegments(sessionId) {
  const res = await fetch(`${API_BASE}/api/session/${sessionId}/segments`);
  if (!res.ok) throw new Error((await res.json()).error || "failed to load extracted data");
  return res.json(); // { duration, beats, segments, meta: { asr_mock, vision_mock }, excluded_segment_ids }
}

export async function restoreSegments(sessionId, segmentIds) {
  const res = await fetch(`${API_BASE}/api/session/${sessionId}/restore`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ segment_ids: segmentIds }),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "restore failed");
  return data; // { reply, warnings, output_video }
}

export function originalVideoUrl(sessionId) {
  return `${API_BASE}/api/video/${sessionId}/original`;
}

export function outputVideoUrl(sessionId, path) {
  return `${API_BASE}${path}`;
}
