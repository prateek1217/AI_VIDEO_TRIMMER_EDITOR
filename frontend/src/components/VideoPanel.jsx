export default function VideoPanel({ videoUrl, label }) {
  return (
    <div className="video-panel">
      <span className="video-label">{label}</span>
      {videoUrl ? (
        <video key={videoUrl} src={videoUrl} controls style={{ width: "100%" }} />
      ) : (
        <div className="video-placeholder">No video yet</div>
      )}
    </div>
  );
}
