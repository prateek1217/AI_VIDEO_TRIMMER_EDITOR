@echo off
REM Starts the Python media worker (ingestion + render) on PYTHON_PORT (default 8001).
REM Explicitly add ffmpeg's bin dir for this process, since a shell opened
REM before the winget install won't see the updated User PATH until restarted.
set "PATH=%PATH%;C:\Users\prakh\AppData\Local\Microsoft\WinGet\Packages\Gyan.FFmpeg.Essentials_Microsoft.Winget.Source_8wekyb3d8bbwe\ffmpeg-8.1.1-essentials_build\bin"
cd /d "%~dp0worker-python"
call .venv\Scripts\activate.bat
uvicorn app.main:app --host 127.0.0.1 --port 8001 --reload
