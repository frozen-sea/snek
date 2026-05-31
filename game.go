package main

import (
	"math/rand"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	GridWidth    = 20
	GridHeight   = 10
	MaxObjects   = 512
	StartLen     = 5
	StartLives   = 3
	AppleExtra   = 10
	MoveInterval = 1.0
	RoundPause   = 3.0
)

type ObjType byte

const (
	ObjNone ObjType = iota
	ObjSnake
	ObjApple
	ObjWall
)

type Dir byte

const (
	DirUp Dir = iota
	DirRight
	DirDown
	DirLeft
)

type GameState byte

const (
	StateMenu GameState = iota
	StateRoundStart
	StatePlaying
	StateGameOver
)

type GameObject struct {
	Type   ObjType
	X, Y   int32
	Dir    Dir
	Owner  byte
	Active bool
}

type Level struct {
	cells [GridHeight][GridWidth]bool
	name  string
}

type Game struct {
	objects  [MaxObjects]GameObject
	freeList []int32

	snakeHuman []int32
	snakeAI    []int32
	apple      int32
	walls      []int32

	state     GameState
	timer     float64
	moveTimer float64

	scoreHuman int
	scoreAI    int
	livesHuman int
	livesAI    int
	ateHuman   int
	ateAI      int

	curLevel int
	levels   []Level

	pendingDir Dir
	gameOverText string
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func wrap(v int32, max int32) int32 {
	v %= max
	if v < 0 {
		v += max
	}
	return v
}

func isOpposite(a, b Dir) bool {
	return (a == DirUp && b == DirDown) ||
		(a == DirDown && b == DirUp) ||
		(a == DirLeft && b == DirRight) ||
		(a == DirRight && b == DirLeft)
}

func dirOffset(d Dir) (int32, int32) {
	switch d {
	case DirUp:
		return 0, -1
	case DirDown:
		return 0, 1
	case DirLeft:
		return -1, 0
	case DirRight:
		return 1, 0
	}
	return 0, 0
}

func NewGame() *Game {
	g := &Game{
		freeList: make([]int32, 0, MaxObjects),
		levels:   defaultLevels(),
	}
	for i := int32(0); i < MaxObjects; i++ {
		g.freeList = append(g.freeList, i)
	}
	g.ResetMatch()
	g.state = StateMenu
	return g
}

func (g *Game) allocObj() int32 {
	n := len(g.freeList)
	if n == 0 {
		panic("object pool exhausted")
	}
	idx := g.freeList[n-1]
	g.freeList = g.freeList[:n-1]
	g.objects[idx] = GameObject{Active: true}
	return idx
}

func (g *Game) freeObj(idx int32) {
	g.objects[idx].Active = false
	g.freeList = append(g.freeList, idx)
}

func (g *Game) ResetMatch() {
	for i := range g.objects {
		if g.objects[i].Active {
			g.freeObj(int32(i))
		}
	}
	g.walls = nil
	g.snakeHuman = nil
	g.snakeAI = nil
	g.apple = -1
	g.scoreHuman = 0
	g.scoreAI = 0
	g.livesHuman = StartLives
	g.livesAI = StartLives
	g.ateHuman = 0
	g.ateAI = 0
	g.pendingDir = DirRight
	g.curLevel = rand.Intn(len(g.levels))
	g.SpawnWalls()
	g.StartRound()
}

func (g *Game) StartRound() {
	for i := range g.objects {
		if g.objects[i].Active && g.objects[i].Type != ObjWall {
			g.freeObj(int32(i))
		}
	}
	g.apple = -1
	g.snakeHuman = g.spawnSnake(2, GridHeight/2, DirRight, 0)
	g.snakeAI = g.spawnSnake(GridWidth-3, GridHeight/2, DirLeft, 1)
	g.SpawnApple()
	g.state = StateRoundStart
	g.timer = RoundPause
	g.moveTimer = 0
	g.pendingDir = DirRight
}

func (g *Game) spawnSnake(startX, startY int32, dir Dir, owner byte) []int32 {
	snake := make([]int32, StartLen)
	for i := 0; i < StartLen; i++ {
		idx := g.allocObj()
		var x, y int32
		switch dir {
		case DirRight:
			x = startX - int32(i)
			y = startY
		case DirLeft:
			x = startX + int32(i)
			y = startY
		case DirUp:
			x = startX
			y = startY + int32(i)
		case DirDown:
			x = startX
			y = startY - int32(i)
		}
		x = wrap(x, GridWidth)
		y = wrap(y, GridHeight)
		g.objects[idx] = GameObject{
			Type: ObjSnake, X: x, Y: y, Dir: dir, Owner: owner, Active: true,
		}
		snake[i] = idx
	}
	return snake
}

func (g *Game) SpawnWalls() {
	level := &g.levels[g.curLevel]
	for y := int32(0); y < GridHeight; y++ {
		for x := int32(0); x < GridWidth; x++ {
			if level.cells[y][x] {
				idx := g.allocObj()
				g.objects[idx] = GameObject{
					Type: ObjWall, X: x, Y: y, Active: true,
				}
				g.walls = append(g.walls, idx)
			}
		}
	}
}

func (g *Game) SpawnApple() {
	empty := make([]struct{ x, y int32 }, 0)
	for y := int32(0); y < GridHeight; y++ {
		for x := int32(0); x < GridWidth; x++ {
			if g.levels[g.curLevel].cells[y][x] {
				continue
			}
			occupied := false
			for i := range g.objects {
				if g.objects[i].Active && g.objects[i].X == x && g.objects[i].Y == y {
					occupied = true
					break
				}
			}
			if !occupied {
				empty = append(empty, struct{ x, y int32 }{x, y})
			}
		}
	}
	if len(empty) == 0 {
		return
	}
	pos := empty[rand.Intn(len(empty))]
	if g.apple != -1 {
		g.freeObj(g.apple)
	}
	idx := g.allocObj()
	g.objects[idx] = GameObject{
		Type: ObjApple, X: pos.x, Y: pos.y, Active: true,
	}
	g.apple = idx
}

func (g *Game) checkCollision(x, y int32, exemptIdx int32) bool {
	for i := range g.objects {
		o := &g.objects[i]
		if !o.Active || o.Type == ObjApple {
			continue
		}
		if int32(i) == exemptIdx {
			continue
		}
		if o.X == x && o.Y == y {
			return true
		}
	}
	return false
}

func (g *Game) applyMove(snake []int32, newX, newY int32, dir Dir, owner byte, eating bool) []int32 {
	newHead := g.allocObj()
	g.objects[newHead] = GameObject{
		Type: ObjSnake, X: newX, Y: newY, Dir: dir, Owner: owner, Active: true,
	}
	newSnake := make([]int32, len(snake)+1)
	newSnake[0] = newHead
	copy(newSnake[1:], snake)
	if !eating {
		g.freeObj(newSnake[len(newSnake)-1])
		return newSnake[:len(newSnake)-1]
	}
	return newSnake
}

func (g *Game) moveBothSnakes() {
	if g.apple == -1 {
		return
	}

	humanDir := g.pendingDir
	aiDir := g.computeAIDir()

	humanHead := g.objects[g.snakeHuman[0]]
	aiHead := g.objects[g.snakeAI[0]]

	hdx, hdy := dirOffset(humanDir)
	adx, ady := dirOffset(aiDir)

	hnx := wrap(humanHead.X+hdx, GridWidth)
	hny := wrap(humanHead.Y+hdy, GridHeight)
	anx := wrap(aiHead.X+adx, GridWidth)
	any := wrap(aiHead.Y+ady, GridHeight)

	humanEats := g.objects[g.apple].X == hnx && g.objects[g.apple].Y == hny
	aiEats := g.objects[g.apple].X == anx && g.objects[g.apple].Y == any

	humanExempt := int32(-1)
	if !humanEats {
		humanExempt = g.snakeHuman[len(g.snakeHuman)-1]
	}
	aiExempt := int32(-1)
	if !aiEats {
		aiExempt = g.snakeAI[len(g.snakeAI)-1]
	}

	humanDies := g.checkCollision(hnx, hny, humanExempt)
	aiDies := g.checkCollision(anx, any, aiExempt)

	if hnx == anx && hny == any {
		humanDies = true
		aiDies = true
	}

	if humanDies && aiDies {
		g.livesHuman--
		g.livesAI--
		g.endRoundBoth()
		return
	}
	if humanDies {
		g.livesHuman--
		g.scoreAI++
		g.endRound(0)
		return
	}
	if aiDies {
		g.livesAI--
		g.scoreHuman++
		g.endRound(1)
		return
	}

	g.snakeHuman = g.applyMove(g.snakeHuman, hnx, hny, humanDir, 0, humanEats)
	g.snakeAI = g.applyMove(g.snakeAI, anx, any, aiDir, 1, aiEats)

	if humanEats || aiEats {
		if g.apple != -1 {
			g.freeObj(g.apple)
			g.apple = -1
		}
		if humanEats {
			g.ateHuman++
			if g.ateHuman >= AppleExtra {
				g.livesHuman++
				g.ateHuman = 0
			}
		}
		if aiEats {
			g.ateAI++
			if g.ateAI >= AppleExtra {
				g.livesAI++
				g.ateAI = 0
			}
		}
		g.SpawnApple()
	}
}

func (g *Game) endRound(deathOwner byte) {
	if deathOwner == 0 {
		if g.livesHuman <= 0 {
			g.state = StateGameOver
			g.gameOverText = "YOU LOSE"
			return
		}
	} else {
		if g.livesAI <= 0 {
			g.state = StateGameOver
			g.gameOverText = "YOU WIN!"
			return
		}
	}
	g.StartRound()
}

func (g *Game) endRoundBoth() {
	if g.livesHuman <= 0 && g.livesAI <= 0 {
		g.state = StateGameOver
		g.gameOverText = "DRAW"
	} else if g.livesHuman <= 0 {
		g.state = StateGameOver
		g.gameOverText = "YOU LOSE"
	} else if g.livesAI <= 0 {
		g.state = StateGameOver
		g.gameOverText = "YOU WIN!"
	} else {
		g.StartRound()
	}
}

func (g *Game) computeAIDir() Dir {
	head := g.objects[g.snakeAI[0]]

	var valid []Dir
	for d := DirUp; d <= DirLeft; d++ {
		if !isOpposite(d, head.Dir) {
			valid = append(valid, d)
		}
	}

	if g.apple == -1 || len(valid) == 0 {
		return head.Dir
	}

	apple := g.objects[g.apple]

	dx := int(apple.X) - int(head.X)
	dy := int(apple.Y) - int(head.Y)
	if dx > GridWidth/2 {
		dx -= GridWidth
	}
	if dx < -GridWidth/2 {
		dx += GridWidth
	}
	if dy > GridHeight/2 {
		dy -= GridHeight
	}
	if dy < -GridHeight/2 {
		dy += GridHeight
	}
	dist := abs(dx) + abs(dy)

	aggression := 0.5
	if g.scoreHuman > g.scoreAI {
		aggression = 0.85
	} else if g.scoreAI > g.scoreHuman {
		aggression = 0.3
	}

	closeness := 1.0 - float64(dist)/float64(GridWidth+GridHeight)
	aggression = (aggression + closeness) / 2.0

	bestDir := head.Dir
	bestScore := -999.0

	for _, d := range valid {
		ndx, ndy := dirOffset(d)
		nx := wrap(head.X+ndx, GridWidth)
		ny := wrap(head.Y+ndy, GridHeight)

		exempt := g.snakeAI[len(g.snakeAI)-1]
		if g.checkCollision(nx, ny, exempt) {
			continue
		}

		ndx2 := int(apple.X) - int(nx)
		ndy2 := int(apple.Y) - int(ny)
		if ndx2 > GridWidth/2 {
			ndx2 -= GridWidth
		}
		if ndx2 < -GridWidth/2 {
			ndx2 += GridWidth
		}
		if ndy2 > GridHeight/2 {
			ndy2 -= GridHeight
		}
		if ndy2 < -GridHeight/2 {
			ndy2 += GridHeight
		}
		newDist := abs(ndx2) + abs(ndy2)

		score := float64(dist - newDist)
		if aggression > rand.Float64()*1.5 {
			score += rand.Float64() * 2.0
		}

		if score > bestScore {
			bestScore = score
			bestDir = d
		}
	}

	return bestDir
}

func (g *Game) ProcessInput() {
	if rl.IsKeyPressed(rl.KeySpace) {
		if g.state == StateMenu || g.state == StateGameOver {
			g.ResetMatch()
			return
		}
	}

	if g.state != StatePlaying && g.state != StateRoundStart {
		return
	}

	var newDir Dir
	pressed := false
	if rl.IsKeyPressed(rl.KeyW) {
		newDir = DirUp
		pressed = true
	}
	if rl.IsKeyPressed(rl.KeyA) {
		newDir = DirLeft
		pressed = true
	}
	if rl.IsKeyPressed(rl.KeyS) {
		newDir = DirDown
		pressed = true
	}
	if rl.IsKeyPressed(rl.KeyD) {
		newDir = DirRight
		pressed = true
	}

	if pressed && len(g.snakeHuman) > 0 {
		curDir := g.objects[g.snakeHuman[0]].Dir
		if !isOpposite(curDir, newDir) {
			g.pendingDir = newDir
		}
	}
}

func (g *Game) FixedUpdate() {
	if g.state == StateMenu || g.state == StateGameOver {
		return
	}

	if g.state == StateRoundStart {
		g.timer -= FixedDt
		if g.timer <= 0 {
			g.timer = 0
			g.state = StatePlaying
			g.moveTimer = 0
		}
		return
	}

	g.moveTimer += FixedDt
	if g.moveTimer >= MoveInterval {
		g.moveTimer -= MoveInterval
		g.moveBothSnakes()
	}
}

func (g *Game) Run() {
	accumulator := 0.0
	for !rl.WindowShouldClose() {
		dt := float64(rl.GetFrameTime())
		if dt > 0.25 {
			dt = 0.25
		}
		accumulator += dt
		for accumulator >= FixedDt {
			g.ProcessInput()
			g.FixedUpdate()
			accumulator -= FixedDt
		}
		g.Draw()
	}
}

func (g *Game) bgColor() rl.Color {
	return rl.Color{R: 65, G: 75, B: 55, A: 255}
}
