@echo off
cd /d "%~dp0..\.."
py -3 scripts\mode.py admin --open
if errorlevel 1 pause
