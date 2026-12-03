@echo off
chcp 65001 >nul
rem ============================================================
rem  飞鸟快验 Windows 版 一键构建脚本
rem
rem  做的事：
rem    1. 用 goversioninfo 把图标+版本信息编译成 resource_windows_amd64.syso
rem    2. go build 出 exe（必须用 "go build ."，不能写 "go build main.go"）
rem
rem  注意：go build main.go 只会编译指定的那一个文件，
rem        同目录下的 .syso 不会被链接，图标就丢了。
rem ============================================================
setlocal

set ROOT=%~dp0
set KY=%ROOT%ky
set DIST=%ROOT%dist

if "%GOROOT%"=="" (
    echo [错误] 未检测到 GOROOT，请先安装 Go 1.25+ 或手动设置 GOROOT
    exit /b 1
)

set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64

rem ---- 同步前端产物 ----
rem 前端属于 //go:embed 资源，web\dist 里的新文件不拷进 VueAdmin，
rem 编译出来的 exe 里就还是上一次的旧界面（这就是"改了前端但界面没变"的原因）。
rem 注意：只动 VueAdmin。VueAgent / webUser 是从官方包提取的产物，
rem       其中的 assets\theme-ky.css 是手工维护的主题覆盖层，不能被清空。
if exist "%ROOT%web\dist\index.html" (
    echo [0/4] 同步前端产物到 ky\app\web\VueAdmin ...
    if exist "%KY%\app\web\VueAdmin\assets" rmdir /s /q "%KY%\app\web\VueAdmin\assets"
    mkdir "%KY%\app\web\VueAdmin\assets"
    xcopy "%ROOT%web\dist\assets" "%KY%\app\web\VueAdmin\assets" /e /i /y >nul
    copy /y "%ROOT%web\dist\index.html" "%KY%\app\web\VueAdmin\index.html" >nul
    echo       已同步 %ROOT%web\dist
) else (
    echo [0/4] 未找到 web\dist，跳过前端同步（请先在 web 目录执行 npm run build）
)

echo [1/4] 生成图标与版本资源...
pushd "%KY%"
if not exist "app\resource\app.ico" (
    echo [错误] 找不到图标文件 app\resource\app.ico
    popd & exit /b 1
)
goversioninfo -o resource_windows_amd64.syso versioninfo.json
if errorlevel 1 (
    echo [错误] goversioninfo 生成失败，请先执行：
    echo        go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
    popd & exit /b 1
)

echo [2/4] 编译...
if not exist "%DIST%" mkdir "%DIST%"
rem -H windowsgui: 桌面控制台是 Win32 自绘窗口，用 GUI 子系统双击才不弹黑框
go build -ldflags "-H windowsgui" -o "%DIST%\feiniao.exe" .
if errorlevel 1 (
    echo [错误] 编译失败
    popd & exit /b 1
)
popd

echo [3/4] 完成
for %%F in ("%DIST%\feiniao.exe") do echo      %%~zF 字节  %DIST%\feiniao.exe
endlocal
