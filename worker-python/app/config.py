import os
from pathlib import Path
from dotenv import load_dotenv

REPO_ROOT = Path(__file__).resolve().parents[2]
load_dotenv(REPO_ROOT / ".env")

NVIDIA_API_BASE_URL = os.getenv("NVIDIA_API_BASE_URL", "https://integrate.api.nvidia.com/v1")

NVIDIA_TEXT_MODEL = os.getenv("NVIDIA_TEXT_MODEL", "nvidia/llama-3.3-nemotron-super-49b-v1")
NVIDIA_TEXT_API_KEY = os.getenv("NVIDIA_TEXT_API_KEY", "")

NVIDIA_VISION_MODEL = os.getenv("NVIDIA_VISION_MODEL", "nvidia/llama-3.1-nemotron-nano-vl-8b-v1")
NVIDIA_VISION_API_KEY = os.getenv("NVIDIA_VISION_API_KEY", "")

NVIDIA_ASR_MODEL = os.getenv("NVIDIA_ASR_MODEL", "nemotron-asr-streaming")
NVIDIA_ASR_API_KEY = os.getenv("NVIDIA_ASR_API_KEY", "")
# Real ASR is hosted via NVIDIA Cloud Functions (NVCF), a gRPC endpoint - not
# the plain REST /v1/chat/completions API the text/vision models use. It
# needs the same NVIDIA_ASR_API_KEY plus a function-id identifying the
# deployed model, taken from the model's "API" tab on build.nvidia.com.
NVIDIA_ASR_GRPC_SERVER = os.getenv("NVIDIA_ASR_GRPC_SERVER", "grpc.nvcf.nvidia.com:443")
NVIDIA_ASR_FUNCTION_ID = os.getenv("NVIDIA_ASR_FUNCTION_ID", "")
NVIDIA_ASR_USE_SSL = os.getenv("NVIDIA_ASR_USE_SSL", "true").lower() != "false"
NVIDIA_ASR_LANGUAGE_CODE = os.getenv("NVIDIA_ASR_LANGUAGE_CODE", "en-US")

PYTHON_PORT = int(os.getenv("PYTHON_PORT", "8001"))

UPLOAD_DIR = REPO_ROOT / os.getenv("UPLOAD_DIR", "uploads")
OUTPUT_DIR = REPO_ROOT / os.getenv("OUTPUT_DIR", "outputs")
UPLOAD_DIR.mkdir(parents=True, exist_ok=True)
OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

VISION_ENABLED = bool(NVIDIA_VISION_API_KEY)
ASR_ENABLED = bool(NVIDIA_ASR_API_KEY and NVIDIA_ASR_FUNCTION_ID)
