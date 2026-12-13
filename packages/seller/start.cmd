@echo off
cd /d "%~dp0..\.."
py -3 scripts\mode.py seller --open
if errorlevel 1 pause
