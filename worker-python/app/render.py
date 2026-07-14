"""Renders an Edit Decision List (ordered list of {start, end} clips) into a
single output video by trimming and concatenating with ffmpeg's
filter_complex, so it works on a single input file without re-encoding
per-clip intermediates.
"""
import subprocess


def render_edl(video_path: str, edl: list, output_path: str, aspect: str | None = None) -> str:
    if not edl:
        raise ValueError("EDL is empty - nothing to render")

    filter_parts = []
    v_labels = []
    a_labels = []
    for i, clip in enumerate(edl):
        start, end = clip["start"], clip["end"]
        filter_parts.append(
            f"[0:v]trim=start={start}:end={end},setpts=PTS-STARTPTS[v{i}]"
        )
        filter_parts.append(
            f"[0:a]atrim=start={start}:end={end},asetpts=PTS-STARTPTS[a{i}]"
        )
        v_labels.append(f"[v{i}]")
        a_labels.append(f"[a{i}]")

    n = len(edl)
    concat_inputs = "".join(f"{v}{a}" for v, a in zip(v_labels, a_labels))
    filter_parts.append(f"{concat_inputs}concat=n={n}:v=1:a=1[outv][outa]")

    video_map = "[outv]"
    if aspect == "9:16":
        # Bidirectional center-crop to a 9:16 window, then normalize to 1080x1920.
        # min(...) on both axes means an already-portrait source isn't distorted.
        filter_parts.append(
            "[outv]crop=w='min(iw,ih*9/16)':h='min(ih,iw*16/9)':"
            "x='(iw-ow)/2':y='(ih-oh)/2',scale=1080:1920,setsar=1[outv2]"
        )
        video_map = "[outv2]"

    filter_complex = ";".join(filter_parts)

    subprocess.run(
        [
            "ffmpeg", "-y", "-i", video_path,
            "-filter_complex", filter_complex,
            "-map", video_map, "-map", "[outa]",
            output_path,
        ],
        capture_output=True, check=True,
    )
    return output_path
