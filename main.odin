package main

import rl "vendor:raylib"

draw_game :: proc() {
    rl.BeginDrawing()
    rl.ClearBackground({178, 167, 149, 255})
    rl.EndDrawing()
}

main :: proc() {
    rl.InitWindow(1280, 720, "Test")
    defer rl.CloseWindow()

    for !rl.WindowShouldClose() {
        draw_game()
    }
}
