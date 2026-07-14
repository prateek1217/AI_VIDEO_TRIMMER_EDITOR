"""Transcript + word-level timestamps via nemotron-asr-streaming.

Real ASR is called via NVIDIA's hosted NVCF (NVIDIA Cloud Functions) gRPC
endpoint (grpc.nvcf.nvidia.com) using the `nvidia-riva-client` package - not
the plain REST /v1/chat/completions API the text/vision models use. This
needs NVIDIA_ASR_API_KEY plus NVIDIA_ASR_FUNCTION_ID (see config.py); no
local GPU or self-hosted container is involved.

Whenever a real transcript isn't available - ASR not configured, the hosted
call fails, or the source video simply has no speech to transcribe - we
return an empty word list rather than fabricating placeholder dialogue.
A fake transcript is worse than none: it grounds downstream LLM calls
(Q&A, semantic matching) in dialogue that was never actually said. Callers
must treat the `no_transcript` flag as "rely on visual_caption/visual_tags
for this video," not "retry with a different transcript."
"""
import logging

import riva.client

from app import config

logger = logging.getLogger(__name__)

FILLER_WORDS = {"um", "uh", "hmm", "erm", "uhh", "umm"}


def _call_asr_streaming(wav_path: str):
    """Calls NVIDIA's hosted nemotron-asr-streaming NIM over gRPC. Expects
    `wav_path` to point to a 16-bit mono WAV file (already produced by
    audio.extract_audio_wav). Returns list[{"word": str, "start": float, "end": float}]
    with timestamps in seconds.

    The hosted function only accepts streaming recognition (not offline/batch -
    confirmed via a live INVALID_ARGUMENT "type=offline" rejection), so the
    audio is fed in as chunks even though we have the whole file up front.
    """
    auth = riva.client.Auth(
        uri=config.NVIDIA_ASR_GRPC_SERVER,
        use_ssl=config.NVIDIA_ASR_USE_SSL,
        metadata_args=[
            ["function-id", config.NVIDIA_ASR_FUNCTION_ID],
            ["authorization", f"Bearer {config.NVIDIA_ASR_API_KEY}"],
        ],
    )
    asr_service = riva.client.ASRService(auth)

    recognition_config = riva.client.RecognitionConfig(
        encoding=riva.client.AudioEncoding.LINEAR_PCM,
        sample_rate_hertz=16000,
        language_code=config.NVIDIA_ASR_LANGUAGE_CODE,
        max_alternatives=1,
        enable_automatic_punctuation=True,
        audio_channel_count=1,
        enable_word_time_offsets=True,
    )
    streaming_config = riva.client.StreamingRecognitionConfig(
        config=recognition_config, interim_results=False
    )

    chunk_iterator = riva.client.AudioChunkFileIterator(wav_path, chunk_n_frames=1600)

    words = []
    responses = asr_service.streaming_response_generator(
        audio_chunks=chunk_iterator, streaming_config=streaming_config
    )
    for response in responses:
        for result in response.results:
            if not result.is_final or not result.alternatives:
                continue
            for w in result.alternatives[0].words:
                words.append({
                    "word": w.word,
                    "start": round(w.start_time / 1000.0, 3),
                    "end": round(w.end_time / 1000.0, 3),
                })
    return words


def transcribe(wav_path: str):
    """Returns (words, no_transcript). `words` is [] whenever no real
    transcript could be produced - never a fabricated placeholder script.
    """
    if not config.ASR_ENABLED:
        return [], True
    try:
        return _call_asr_streaming(wav_path), False
    except Exception as e:
        logger.warning("asr.transcribe: real ASR call failed, reporting no transcript: %s", e)
        return [], True
