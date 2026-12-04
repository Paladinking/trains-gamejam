#!/usr/bin/env bash
set -euo pipefail

ODIN_DIR="$(odin root)"
ODIN_DIR="${ODIN_DIR%/}"

mkdir -p "build"

# 1. Compile Odin to an object file (no linking)
odin build client \
    -target:js_wasm32 \
    -build-mode:obj \
    -define:RAYLIB_WASM_LIB=env.o \
    -define:RAYGUI_WASM_LIB=env.o \
    -out:"build/game.wasm.o"

cp "$ODIN_DIR/core/sys/wasm/js/odin.js" "build/odin.js"

LIBS=("$ODIN_DIR/vendor/raylib/wasm/libraylib.web.a")

FLAGS=(-sUSE_GLFW=3 -sWASM_BIGINT -sWARN_ON_UNDEFINED_SYMBOLS=0 --shell-file "index_template.html")

emcc -o "build/index.html" "build/game.wasm.o" "${LIBS[@]}" "${FLAGS[@]}"
