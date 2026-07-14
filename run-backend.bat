@echo off
REM Starts the Go chat/API server on GO_PORT (default 8000).
cd /d "%~dp0backend-go"
go run ./cmd/server
