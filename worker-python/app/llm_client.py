"""Thin wrapper around NVIDIA NIM's OpenAI-compatible chat completions API.

Used for the vision model (per-segment frame captioning). The text model
(Nemotron) is called from the Go server instead - this client only serves
calls that originate from the Python media worker.
"""
import base64
import requests

from app import config


class NvidiaChatError(RuntimeError):
    pass


def _post_chat_completion(base_url, api_key, model, messages, max_tokens=256):
    resp = requests.post(
        f"{base_url}/chat/completions",
        headers={
            "Accept": "application/json",
            "Content-Type": "application/json",
            "Authorization": f"Bearer {api_key}",
        },
        json={
            "model": model,
            "messages": messages,
            "max_tokens": max_tokens,
            "stream": False,
        },
        timeout=60,
    )
    resp.raise_for_status()
    data = resp.json()
    return data["choices"][0]["message"]["content"]


def vision_caption(image_bytes: bytes, prompt: str, max_tokens: int = 200) -> str:
    """Send a single frame + prompt to the vision-reasoning model, return raw text content."""
    if not config.VISION_ENABLED:
        raise NvidiaChatError("vision model not configured")

    b64 = base64.b64encode(image_bytes).decode("ascii")
    data_url = f"data:image/jpeg;base64,{b64}"
    messages = [
        {"role": "system", "content": "You are a precise visual scene describer for a video editing tool."},
        {
            "role": "user",
            "content": [
                {"type": "image_url", "image_url": {"url": data_url}},
                {"type": "text", "text": prompt},
            ],
        },
    ]
    return _post_chat_completion(
        config.NVIDIA_API_BASE_URL,
        config.NVIDIA_VISION_API_KEY,
        config.NVIDIA_VISION_MODEL,
        messages,
        max_tokens=max_tokens,
    )
