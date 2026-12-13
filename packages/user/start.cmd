@echo off
cd /d "%~dp0..\.."
py -3 scripts\mode.py user --open
if errorlevel 1 pause
