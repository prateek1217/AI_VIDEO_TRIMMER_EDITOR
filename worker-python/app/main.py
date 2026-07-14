import threading
import uuid

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from app import config
from app.segment_builder import build_segments
from app.render import render_edl

app = FastAPI(title="trim-engine-media-worker")

_jobs: dict[str, dict] = {}


class IngestRequest(BaseModel):
    video_path: str


class RenderClip(BaseModel):
    start: float
    end: float


class RenderRequest(BaseModel):
    video_path: str
    edl: list[RenderClip]
    output_path: str
    aspect: str | None = None


def _run_ingest(job_id: str, video_path: str):
    try:
        result = build_segments(video_path)
        _jobs[job_id] = {"status": "done", "result": result}
    except Exception as e:
        _jobs[job_id] = {"status": "error", "error": str(e)}


@app.post("/ingest")
def ingest(req: IngestRequest):
    job_id = str(uuid.uuid4())
    _jobs[job_id] = {"status": "running"}
    thread = threading.Thread(target=_run_ingest, args=(job_id, req.video_path), daemon=True)
    thread.start()
    return {"job_id": job_id}


@app.get("/ingest/{job_id}/status")
def ingest_status(job_id: str):
    job = _jobs.get(job_id)
    if not job:
        raise HTTPException(status_code=404, detail="unknown job_id")
    return {"status": job["status"], "error": job.get("error")}


@app.get("/ingest/{job_id}/result")
def ingest_result(job_id: str):
    job = _jobs.get(job_id)
    if not job:
        raise HTTPException(status_code=404, detail="unknown job_id")
    if job["status"] != "done":
        raise HTTPException(status_code=409, detail=f"job status is {job['status']}")
    return job["result"]


@app.post("/render")
def render(req: RenderRequest):
    try:
        edl = [{"start": c.start, "end": c.end} for c in req.edl]
        output_path = render_edl(req.video_path, edl, req.output_path, req.aspect)
        return {"output_path": output_path}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="127.0.0.1", port=config.PYTHON_PORT)
