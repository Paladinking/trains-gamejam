package main

import rl "vendor:raylib"

@(export)
main_start :: proc "c" () {
    rl.InitWindow(1280, 720, "Game")
}

@(export)
main_update :: proc "c" () -> bool {
    rl.BeginDrawing()
    rl.ClearBackground(rl.RED)
    rl.EndDrawing()
    when ODIN_OS != .JS {
        if rl.WindowShouldClose() do return false
    }
    return true
}

@(export)
main_end :: proc "c" () {
    rl.CloseWindow()
}
