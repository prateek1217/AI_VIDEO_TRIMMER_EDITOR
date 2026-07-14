"""Per-segment visual understanding via a vision-language NIM model.

One frame is sampled per segment (midpoint) and sent to the vision model with
a prompt asking for a short caption + a flat tag list, requested as JSON so
segment_builder can parse it directly. Falls back to a deterministic mock
when NVIDIA_VISION_API_KEY isn't set yet, or if the real call errors.
"""
import json
import logging
import re
import subprocess
import tempfile

from app import config, llm_client

logger = logging.getLogger(__name__)

PROMPT = (
    "You are analyzing one frame from a video that may have no usable audio "
    "or speech transcript - this description can be the ONLY signal available "
    "for deciding what to keep or cut, so be specific and concrete rather than "
    "generic. Write a detailed one-to-two sentence caption covering: the main "
    "subject/person(s), the specific action or event happening (use a concrete "
    "action verb - e.g. dribbling, shooting, celebrating, talking, walking, "
    "waiting, laughing), any notable outcome visible (e.g. scored, missed, "
    "fell, high-fived), and the setting (indoor/outdoor, room or venue type). "
    "Also identify the single main ACTIVITY in the frame as one short "
    "lowercase gerund phrase of 1-3 words (e.g. 'dancing', 'sliding down', "
    "'talking to camera', 'sitting', 'jumping over logs') - pick the most "
    "specific verb that describes what the main subject is DOING, never 'none' "
    "or 'unknown' (use 'standing' or 'posing' if truly static). "
    "Then list up to 8 concrete visual tags covering objects, setting, the "
    "action, the outcome, and people/count present. Avoid vague tags like "
    "'scene' or 'moment' - prefer specific nouns and verbs. "
    "Respond as strict JSON only, no other text: "
    '{"caption": "...", "activity": "...", "tags": ["...", "..."]}'
)


def _sample_frame(video_path: str, timestamp: float) -> bytes:
    with tempfile.NamedTemporaryFile(suffix=".jpg", delete=False) as tmp:
        frame_path = tmp.name
    subprocess.run(
        [
            "ffmpeg", "-y", "-ss", str(max(timestamp, 0)), "-i", video_path,
            "-frames:v", "1", "-q:v", "2", frame_path,
        ],
        capture_output=True, check=True,
    )
    with open(frame_path, "rb") as f:
        return f.read()


def _parse_caption_response(text: str):
    match = re.search(r"\{.*\}", text, re.DOTALL)
    if not match:
        return text.strip()[:200], []
    try:
        obj = json.loads(match.group(0))
        caption = obj.get("caption", "")
        tags = obj.get("tags", [])
        # Surface the model's dedicated activity answer as the first tag so
        # activity-based prompts ("remove the dancing parts") can match it via
        # both exact tag filtering and semantic caption/tag matching.
        activity = (obj.get("activity") or "").strip().lower()
        if activity and activity not in {t.lower() for t in tags}:
            tags = [activity] + tags
        return caption, tags
    except json.JSONDecodeError:
        return text.strip()[:200], []


def _mock_caption(midpoint: float, duration: float):
    """Deterministic, position-based placeholder so downstream visual-semantic
    matching is exercisable before a real vision key is configured.
    """
    fraction = midpoint / duration if duration else 0
    if fraction < 0.15:
        return "opening shot of a person facing the camera indoors", ["indoor", "person", "intro"]
    if fraction > 0.85:
        return "closing shot of a person waving to the camera indoors", ["indoor", "person", "outro"]
    return "person at a desk talking to the camera with a laptop visible", ["indoor", "person", "laptop", "office"]


def caption_segment(video_path: str, start: float, end: float, duration: float):
    midpoint = (start + end) / 2
    if not config.VISION_ENABLED:
        caption, tags = _mock_caption(midpoint, duration)
        return caption, tags, True
    try:
        frame_bytes = _sample_frame(video_path, midpoint)
        text = llm_client.vision_caption(frame_bytes, PROMPT)
        caption, tags = _parse_caption_response(text)
        return caption, tags, False
    except Exception as e:
        logger.warning("vision.caption_segment: real call failed, falling back to mock: %s", e)
        caption, tags = _mock_caption(midpoint, duration)
        return caption, tags, True
