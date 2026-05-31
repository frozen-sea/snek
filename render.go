package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	WinWidth  = 640
	WinHeight = 360
	TileSize  = 32
	HudY      = 8
	HudFont   = 20
	GridTop   = 30
)

var (
	humanColor = rl.Color{R: 0, G: 220, B: 0, A: 255}
	aiColor    = rl.Color{R: 230, G: 210, B: 0, A: 255}
	appleColor = rl.Color{R: 230, G: 30, B: 30, A: 255}
	wallColor  = rl.Black
)

const FixedDt = 1.0 / 60.0

func gridToScreen(gx, gy int32) (int32, int32) {
	return gx * TileSize, GridTop + gy*TileSize
}

func (g *Game) Draw() {
	rl.BeginDrawing()
	rl.ClearBackground(g.bgColor())

	for i := range g.objects {
		o := &g.objects[i]
		if !o.Active {
			continue
		}
		sx, sy := gridToScreen(o.X, o.Y)
		var c rl.Color
		switch o.Type {
		case ObjSnake:
			if o.Owner == 0 {
				c = humanColor
			} else {
				c = aiColor
			}
		case ObjApple:
			c = appleColor
		case ObjWall:
			c = wallColor
		default:
			continue
		}
		rl.DrawRectangle(sx, sy, TileSize, TileSize, c)
	}

	g.drawHUD()

	rl.EndDrawing()
}

func (g *Game) drawHUD() {
	livesStr := ""
	for i := 0; i < g.livesHuman; i++ {
		livesStr += "\u2665 "
	}
	rl.DrawText(livesStr, 10, HudY, HudFont, humanColor)

	scoreStr := fmt.Sprintf("%d - %d", g.scoreHuman, g.scoreAI)
	scoreWidth := rl.MeasureText(scoreStr, HudFont)
	rl.DrawText(scoreStr, WinWidth/2-scoreWidth/2, HudY, HudFont, rl.White)

	aiLivesStr := ""
	for i := 0; i < g.livesAI; i++ {
		aiLivesStr += "\u2665 "
	}
	aiLivesWidth := rl.MeasureText(aiLivesStr, HudFont)
	rl.DrawText(aiLivesStr, WinWidth-int32(aiLivesWidth)-10, HudY, HudFont, aiColor)

	switch g.state {
	case StateMenu:
		title := "SNAKE"
		tw := rl.MeasureText(title, 48)
		rl.DrawText(title, WinWidth/2-tw/2, WinHeight/2-60, 48, rl.White)

		sub := "Press SPACE to start"
		sw := rl.MeasureText(sub, HudFont)
		rl.DrawText(sub, WinWidth/2-sw/2, WinHeight/2, HudFont, rl.LightGray)

	case StateRoundStart:
		secs := int(g.timer) + 1
		secStr := fmt.Sprintf("%d", secs)
		sw := rl.MeasureText(secStr, 48)
		rl.DrawText(secStr, WinWidth/2-sw/2, WinHeight/2-24, 48, rl.White)

	case StateGameOver:
		tw := rl.MeasureText(g.gameOverText, 48)
		rl.DrawText(g.gameOverText, WinWidth/2-tw/2, WinHeight/2-60, 48, rl.White)

		scoreStr2 := fmt.Sprintf("Final Score: %d - %d", g.scoreHuman, g.scoreAI)
		sw := rl.MeasureText(scoreStr2, HudFont)
		rl.DrawText(scoreStr2, WinWidth/2-sw/2, WinHeight/2, HudFont, rl.LightGray)

		sub2 := "Press SPACE to play again"
		sw2 := rl.MeasureText(sub2, HudFont-4)
		rl.DrawText(sub2, WinWidth/2-sw2/2, WinHeight/2+30, HudFont-4, rl.Gray)

	default:
	}
}
