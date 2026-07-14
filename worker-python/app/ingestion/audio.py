"""Audio-side signal processing: duration, silence, beats, energy.

Everything here is plain ffmpeg/numpy/scipy signal processing - no ML model
involved, so it works with zero API keys.
"""
import json
import re
import subprocess
import wave

import numpy as np


def get_duration(video_path: str) -> float:
    out = subprocess.run(
        [
            "ffprobe", "-v", "error", "-show_entries", "format=duration",
            "-of", "json", video_path,
        ],
        capture_output=True, text=True, check=True,
    )
    return float(json.loads(out.stdout)["format"]["duration"])


def extract_audio_wav(video_path: str, wav_path: str, sample_rate: int = 16000) -> str:
    subprocess.run(
        [
            "ffmpeg", "-y", "-i", video_path,
            "-vn", "-ac", "1", "-ar", str(sample_rate), "-f", "wav", wav_path,
        ],
        capture_output=True, check=True,
    )
    return wav_path


def read_wav_samples(wav_path: str):
    with wave.open(wav_path, "rb") as w:
        n = w.getnframes()
        sr = w.getframerate()
        raw = w.readframes(n)
    samples = np.frombuffer(raw, dtype=np.int16).astype(np.float32) / 32768.0
    return samples, sr


_SILENCE_LINE = re.compile(
    r"silence_(start|end): (?P<t>[-\d.]+)"
)


def detect_silence(video_path: str, noise_db: str = "-30dB", min_duration: float = 0.4):
    """Returns list of (start, end) silence intervals using ffmpeg's silencedetect filter."""
    proc = subprocess.run(
        [
            "ffmpeg", "-i", video_path, "-af",
            f"silencedetect=noise={noise_db}:d={min_duration}",
            "-f", "null", "-",
        ],
        capture_output=True, text=True,
    )
    intervals = []
    start = None
    for line in proc.stderr.splitlines():
        if "silence_start" in line:
            m = _SILENCE_LINE.search(line)
            if m:
                start = float(m.group("t"))
        elif "silence_end" in line and start is not None:
            m = _SILENCE_LINE.search(line)
            if m:
                intervals.append((start, float(m.group("t"))))
                start = None
    return intervals


def segment_energy(samples: np.ndarray, sr: int, start: float, end: float) -> float:
    lo = max(0, int(start * sr))
    hi = min(len(samples), int(end * sr))
    if hi <= lo:
        return 0.0
    chunk = samples[lo:hi]
    return float(np.sqrt(np.mean(chunk ** 2)))


def detect_beats(samples: np.ndarray, sr: int, window_s: float = 0.05):
    """Lightweight onset/beat detector: short-time energy envelope + local-maxima peak picking.

    Not a substitute for a full beat tracker, but gives usable cut points for
    "cut on every beat" / cinematic pacing requests without extra heavy deps.
    """
    if len(samples) == 0:
        return []
    win = max(1, int(window_s * sr))
    n_windows = len(samples) // win
    if n_windows < 2:
        return []
    energy = np.array([
        np.sqrt(np.mean(samples[i * win:(i + 1) * win] ** 2))
        for i in range(n_windows)
    ])
    threshold = energy.mean() + 0.5 * energy.std()
    beats = []
    min_gap_windows = max(1, int(0.25 / window_s))
    last_beat_idx = -min_gap_windows
    for i in range(1, n_windows - 1):
        if energy[i] > threshold and energy[i] >= energy[i - 1] and energy[i] >= energy[i + 1]:
            if i - last_beat_idx >= min_gap_windows:
                beats.append(round(i * window_s, 3))
                last_beat_idx = i
    return beats
