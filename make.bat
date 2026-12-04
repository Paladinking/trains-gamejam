@echo off

for /f "delims=" %%i in ('where odin') do set "ODIN_PATH=%%~dpi"
if "%ODIN_PATH%"=="" (
    echo Could not find Odin
    exit /b 1
)

if not exist build mkdir build

odin build client -target:js_wasm32 -build-mode:obj -define:RAYLIB_WASM_LIB=env.o -define:RAYGUI_WASM_LIB=env.o -out:"build\game.wasm.o"
if errorlevel 1 exit /b 1

copy /y "%ODIN_PATH%core\sys\wasm\js\odin.js" "build\odin.js" >nul
if errorlevel 1 exit /b 1

set LIBS="%ODIN_PATH%vendor\raylib\wasm\libraylib.web.a"

set FLAGS=-sUSE_GLFW=3 -sWASM_BIGINT -sWARN_ON_UNDEFINED_SYMBOLS=0 --shell-file index_template.html

call emcc -o "build\index.html" "build\game.wasm.o" %LIBS% %FLAGS%
if errorlevel 1 exit /b 1

endlocal
