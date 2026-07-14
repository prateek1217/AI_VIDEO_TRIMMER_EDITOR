"""Builds the segment table: the single per-video artifact every prompt is
resolved against. Runs once per upload, independent of any user request.
"""
import os
import tempfile

from app.ingestion import audio, scenes, asr, vision
from app.ingestion.asr import FILLER_WORDS

MIN_SEGMENT_DURATION = 0.15


def _merge_boundaries(duration, scene_bounds, silence_intervals):
    points = {0.0, round(duration, 3)}
    for s, e in scene_bounds:
        points.add(round(s, 3))
        points.add(round(e, 3))
    for s, e in silence_intervals:
        points.add(round(max(s, 0.0), 3))
        points.add(round(min(e, duration), 3))
    return sorted(p for p in points if 0.0 <= p <= duration)


def _overlaps_silence(start, end, silence_intervals):
    for s, e in silence_intervals:
        overlap = max(0.0, min(end, e) - max(start, s))
        if overlap >= 0.6 * (end - start):
            return True
    return False


def _words_in_range(words, start, end):
    return [w for w in words if w["start"] >= start - 0.05 and w["end"] <= end + 0.05]


def _scene_type_from_tags(tags):
    tagset = {t.lower() for t in tags}
    if "outdoor" in tagset:
        return "outdoor"
    if "office" in tagset:
        return "office"
    if "indoor" in tagset:
        return "indoor"
    return "unknown"


def build_segments(video_path: str) -> dict:
    duration = audio.get_duration(video_path)

    with tempfile.TemporaryDirectory() as tmp_dir:
        wav_path = audio.extract_audio_wav(video_path, os.path.join(tmp_dir, "audio.wav"))
        samples, sr = audio.read_wav_samples(wav_path)
        silence_intervals = audio.detect_silence(video_path)
        beats = audio.detect_beats(samples, sr)
        words, no_transcript = asr.transcribe(wav_path)

    scene_bounds = scenes.detect_scenes(video_path, duration)

    boundaries = _merge_boundaries(duration, scene_bounds, silence_intervals)

    segments = []
    vision_is_mock = False
    for i in range(len(boundaries) - 1):
        start, end = boundaries[i], boundaries[i + 1]
        if end - start < MIN_SEGMENT_DURATION:
            continue

        seg_words = _words_in_range(words, start, end)
        transcript = " ".join(w["word"] for w in seg_words)
        # Strip punctuation before matching so ASR tokens like "Um." or "uh,"
        # still register as filler.
        filler_words = [w["word"] for w in seg_words if w["word"].lower().strip(".,!?;:") in FILLER_WORDS]
        # The "gap in words implies a pause" heuristic only makes sense when
        # this video actually has spoken words to have gaps between - if ASR
        # ran but found zero words anywhere (e.g. a music-only clip), every
        # segment would falsely register as silence even with loud audio.
        # A segment that contains real transcribed words is never silence, even
        # if a detected silence interval covers most of it (e.g. a short word
        # followed by a long pause) - otherwise "remove silences" deletes speech.
        is_silence = not seg_words and _overlaps_silence(start, end, silence_intervals)
        if words:
            is_silence = is_silence or (not seg_words and end - start > 0.3)

        caption, tags, is_mock = vision.caption_segment(video_path, start, end, duration)
        vision_is_mock = vision_is_mock or is_mock

        energy = audio.segment_energy(samples, sr, start, end)

        segments.append({
            "id": f"seg_{i:03d}",
            "start": round(start, 3),
            "end": round(end, 3),
            "transcript": transcript,
            "speaker": "me",
            "is_silence": is_silence,
            "filler_words": filler_words,
            "visual_caption": caption,
            "visual_tags": tags,
            "audio_events": [],
            "scene_type": _scene_type_from_tags(tags),
            "energy_score": round(energy, 4),
        })

    return {
        "duration": round(duration, 3),
        "beats": beats,
        "segments": segments,
        "meta": {
            "asr_mock": no_transcript,
            "vision_mock": vision_is_mock,
        },
    }
