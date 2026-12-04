package main

import "base:runtime"
import rl "vendor:raylib"
import "core:fmt"
import "core:math"
import "core:strings"




draw_game :: proc() {
    rl.BeginDrawing()
    rl.ClearBackground({178, 167, 149, 255})
    rl.EndDrawing()
}

main :: proc() {
    // Init
    rl.InitWindow(1280, 720, "Test")

    for !rl.WindowShouldClose() {

        draw_game()
    }

    // Deinit
    rl.CloseWindow()
}
