package main

import (
	"reaylibtest/pkg/raylib"
)

func main() {
	raylib.InitWindow(800, 400, "raylib [core] example - basic window")

	ballPosition := raylib.Vector2{X: 400, Y: 200}

	for !raylib.WindowShouldClose() {
		if raylib.IsKeyDown(raylib.KEY_RIGHT) {
			ballPosition.X += 2.0
		}
		if raylib.IsKeyDown(raylib.KEY_LEFT) {
			ballPosition.X -= 2.0
		}
		if raylib.IsKeyDown(raylib.KEY_UP) {
			ballPosition.Y -= 2.0
		}
		if raylib.IsKeyDown(raylib.KEY_DOWN) {
			ballPosition.Y += 2.0
		}

		raylib.BeginDrawing()
		raylib.DrawFPS(10, 10)

		raylib.ClearBackground(raylib.RayWhite)
		raylib.DrawText("move the ball with arrow keys", 10, 10, 20, raylib.DarkGray)
		raylib.DrawCircleV(ballPosition.X, ballPosition.Y, 20.0, 255, 0, 0, 255)

		raylib.EndDrawing()
	}
	raylib.CloseWindow()
}
