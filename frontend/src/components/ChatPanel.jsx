import { useState } from "react";

export default function ChatPanel({ messages, onSend, disabled }) {
  const [text, setText] = useState("");

  function submit(e) {
    e.preventDefault();
    if (!text.trim() || disabled) return;
    onSend(text.trim());
    setText("");
  }

  return (
    <div className="chat-panel">
      <div className="chat-messages">
        {messages.map((m, i) => (
          <div key={i} className={`chat-message ${m.role}`}>
            <div className="bubble">
              <p>{m.text}</p>
              {m.warnings?.length > 0 && (
                <ul className="warnings">
                  {m.warnings.map((w, j) => (
                    <li key={j}>{w}</li>
                  ))}
                </ul>
              )}
              {m.mockNotice && <p className="mock-notice">{m.mockNotice}</p>}
              {m.ingestionNotice && <p className="mock-notice">{m.ingestionNotice}</p>}
            </div>
          </div>
        ))}
        {disabled && (
          <div className="chat-message assistant">
            <div className="bubble">
              <p>Thinking...</p>
            </div>
          </div>
        )}
      </div>
      <form className="chat-input" onSubmit={submit}>
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder='e.g. "Remove filler words" or "Make this under 30 seconds"'
          disabled={disabled}
        />
        <button type="submit" disabled={disabled || !text.trim()}>
          Send
        </button>
      </form>
    </div>
  );
}
