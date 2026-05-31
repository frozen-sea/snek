package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(WinWidth, WinHeight, "Snek")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	NewGame().Run()
}
