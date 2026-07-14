import { useEffect, useRef, useState } from "react";
import "./App.css";
import UploadPanel from "./components/UploadPanel";
import ChatPanel from "./components/ChatPanel";
import VideoPanel from "./components/VideoPanel";
import SegmentsPanel from "./components/SegmentsPanel";
import { getSessionStatus, outputVideoUrl, sendChatMessage } from "./api";

export default function App() {
  const [sessionId, setSessionId] = useState(null);
  const [ingestStatus, setIngestStatus] = useState(null);
  const [ingestError, setIngestError] = useState("");
  const [messages, setMessages] = useState([]);
  const [videoUrl, setVideoUrl] = useState(null);
  const [videoLabel, setVideoLabel] = useState("Original");
  const [sending, setSending] = useState(false);
  const [showSegments, setShowSegments] = useState(false);
  const pollRef = useRef(null);

  function handleUploaded(id, file) {
    setSessionId(id);
    setVideoUrl(URL.createObjectURL(file));
    setVideoLabel("Original (uploaded)");
    setIngestStatus("running");
    setMessages([]);
  }

  useEffect(() => {
    if (!sessionId || ingestStatus === "done" || ingestStatus === "error") return;
    pollRef.current = setInterval(async () => {
      try {
        const st = await getSessionStatus(sessionId);
        setIngestStatus(st.status);
        if (st.status === "error") setIngestError(st.error || "ingestion failed");
        if (st.status === "done" || st.status === "error") clearInterval(pollRef.current);
      } catch (e) {
        setIngestStatus("error");
        setIngestError(e.message);
        clearInterval(pollRef.current);
      }
    }, 1500);
    return () => clearInterval(pollRef.current);
  }, [sessionId, ingestStatus]);

  function applyChatResult(res, videoLabelText) {
    setMessages((prev) => [
      ...prev,
      {
        role: "assistant",
        text: res.reply,
        warnings: res.warnings,
        mockNotice: res.mock_notice,
        ingestionNotice: res.ingestion_notice,
      },
    ]);
    if (res.output_video) {
      setVideoUrl(outputVideoUrl(sessionId, res.output_video));
      setVideoLabel(videoLabelText);
    }
  }

  async function handleSend(text) {
    setMessages((prev) => [...prev, { role: "user", text }]);
    setSending(true);
    try {
      const res = await sendChatMessage(sessionId, text);
      applyChatResult(res, `Edited: "${text}"`);
    } catch (e) {
      setMessages((prev) => [...prev, { role: "assistant", text: `Error: ${e.message}` }]);
    } finally {
      setSending(false);
    }
  }

  function handleRestored(res) {
    applyChatResult(res, "Edited: restored segment");
  }

  return (
    <div className="app">
      {!sessionId ? (
        <UploadPanel onUploaded={handleUploaded} />
      ) : (
        <div className="workspace">
          <div className="workspace-video">
            <VideoPanel videoUrl={videoUrl} label={videoLabel} />
            {ingestStatus !== "done" && (
              <p className="ingest-status">
                {ingestStatus === "error"
                  ? `Ingestion failed: ${ingestError}`
                  : "Analyzing video (transcript, scenes, silence, visuals)..."}
              </p>
            )}
            {ingestStatus === "done" && (
              <button className="view-extraction-btn" onClick={() => setShowSegments(true)}>
                View extracted data (ASR + vision)
              </button>
            )}
          </div>
          <div className="workspace-chat">
            <ChatPanel messages={messages} onSend={handleSend} disabled={sending || ingestStatus !== "done"} />
          </div>
        </div>
      )}
      {showSegments && (
        <SegmentsPanel sessionId={sessionId} onClose={() => setShowSegments(false)} onRestored={handleRestored} />
      )}
    </div>
  );
}
