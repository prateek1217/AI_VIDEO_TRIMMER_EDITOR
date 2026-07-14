"""Shot/scene boundary detection - algorithmic (PySceneDetect content-aware
detector), no ML model or API key required.
"""


def detect_scenes(video_path: str, duration: float):
    """Returns list of (start, end) covering the full duration."""
    try:
        from scenedetect import open_video, SceneManager
        from scenedetect.detectors import ContentDetector

        video = open_video(video_path)
        scene_manager = SceneManager()
        scene_manager.add_detector(ContentDetector(threshold=27.0))
        scene_manager.detect_scenes(video)
        scene_list = scene_manager.get_scene_list()
        if not scene_list:
            return [(0.0, duration)]
        return [
            (start.get_seconds(), end.get_seconds())
            for start, end in scene_list
        ]
    except Exception:
        # scenedetect unavailable or failed on this file - fall back to a
        # single scene spanning the whole video rather than failing ingestion.
        return [(0.0, duration)]
