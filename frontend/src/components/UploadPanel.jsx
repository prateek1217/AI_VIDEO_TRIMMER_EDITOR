import { useRef, useState } from "react";
import { uploadVideo } from "../api";

export default function UploadPanel({ onUploaded }) {
  const inputRef = useRef(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function handleFile(file) {
    if (!file) return;
    setBusy(true);
    setError("");
    try {
      const { session_id } = await uploadVideo(file);
      onUploaded(session_id, file);
    } catch (e) {
      setError(e.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="upload-panel">
      <h2>Personalized AI Trim Engine</h2>
      <p>Upload a video, then tell it what to trim in plain English.</p>
      <button disabled={busy} onClick={() => inputRef.current?.click()}>
        {busy ? "Uploading..." : "Choose a video"}
      </button>
      <input
        ref={inputRef}
        type="file"
        accept="video/*"
        style={{ display: "none" }}
        onChange={(e) => handleFile(e.target.files[0])}
      />
      {error && <p className="error">{error}</p>}
    </div>
  );
}
