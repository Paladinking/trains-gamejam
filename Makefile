build/game.wasm.o: client client\main.odin
	odin build client -target:js_wasm32 -build-mode:obj -define:RAYLIB_WASM_LIB=env.o -define:RAYGUI_WASM_LIB=env.o -out:build\game.wasm.o

build/index.hmtl: index_template.html build\game.wasm.o
	emcc -o build\index.html build\game.wasm.o "C:\Program Files\Odin\vendor\raylib\wasm\libraylib.web.a" -sUSE_GLFW=3 -sWASM_BIGINT -sWARN_ON_UNDEFINED_SYMBOLS=0  --shell-file index_template.html
