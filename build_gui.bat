@echo off
setlocal
cd /d "%~dp0"

set "RSRC_EXE="
for /f "delims=" %%i in ('where rsrc.exe 2^>nul') do (
    set "RSRC_EXE=%%i"
    goto :after_rsrc_search
)

if not defined RSRC_EXE if exist "%GOPATH%\bin\rsrc.exe" set "RSRC_EXE=%GOPATH%\bin\rsrc.exe"

:after_rsrc_search
if defined RSRC_EXE (
    echo 正在嵌入图标和manifest...
    "%RSRC_EXE%" -manifest PortManager.exe.manifest -ico PortManager.ico -o rsrc_windows_amd64.syso
    if errorlevel 1 (
        echo 资源文件生成失败。
        pause
        exit /b 1
    )
    goto :build
)

set "WINDRES_EXE="
for /f "delims=" %%i in ('where windres.exe 2^>nul') do (
    set "WINDRES_EXE=%%i"
    goto :after_windres_search
)

:after_windres_search
if defined WINDRES_EXE (
    echo 正在使用 windres 嵌入图标和manifest...
    "%WINDRES_EXE%" --target=pe-x86-64 -i PortManager.rc -O coff -o rsrc_windows_amd64.syso
    if errorlevel 1 (
        echo 资源文件生成失败。
        pause
        exit /b 1
    )
    goto :build
)

echo 未找到 rsrc.exe 或 windres.exe，无法嵌入图标和manifest。
pause
exit /b 1

:build
echo 正在编译应用...
go build -ldflags "-H=windowsgui" -o PortManager.exe .
if errorlevel 1 (
    echo.
    echo 构建失败。
    pause
    exit /b 1
)
echo.
echo 构建完成：PortManager.exe (windowsgui 含图标)
pause
