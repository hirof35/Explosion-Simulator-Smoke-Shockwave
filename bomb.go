package main

import (
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

type Shockwave struct {
	x, y      float32
	radius    float32
	maxRadius float32
	alpha     float64
	width     float32
}

type Smoke struct {
	x, y   float64
	vx, vy float64
	alpha  float64
	decay  float64
	size   float32
	gray   uint8
}

type Spark struct {
	x, y   float64
	vx, vy float64
	alpha  float64
	decay  float64
	size   float32
	g      uint8
}

type Game struct {
	shockwaves []Shockwave
	smokes     []Smoke
	sparks     []Spark
}

func (g *Game) spawnExplosion(x, y float64) {
	// 衝撃波
	g.shockwaves = append(g.shockwaves, Shockwave{
		x: float32(x), y: float32(y),
		radius: 5, maxRadius: 180, alpha: 0.9, width: 10,
	})

	// 煙
	for i := 0; i < 45; i++ {
		angle := rand.Float64() * 2 * math.Pi
		speed := rand.Float64()*3 + 0.5
		g.smokes = append(g.smokes, Smoke{
			x:     x + (rand.Float64()-0.5)*20,
			y:     y + (rand.Float64()-0.5)*20,
			vx:    math.Cos(angle) * speed,
			vy:    math.Sin(angle) * speed,
			alpha: 0.5,
			decay: rand.Float64()*0.008 + 0.006,
			size:  float32(rand.Float64()*12 + 10),
			gray:  uint8(rand.Intn(50) + 60),
		})
	}

	// 火花
	for i := 0; i < 110; i++ {
		angle := rand.Float64() * 2 * math.Pi
		speed := rand.Float64()*9 + 2
		g.sparks = append(g.sparks, Spark{
			x: x, y: y,
			vx: math.Cos(angle) * speed, vy: math.Sin(angle) * speed,
			alpha: 1.0, decay: rand.Float64()*0.02 + 0.015,
			size: float32(rand.Float64()*4 + 2), g: uint8(rand.Intn(200)),
		})
	}
}

func (g *Game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		g.spawnExplosion(float64(mx), float64(my))
	}

	// 衝撃波の更新
	aliveWaves := g.shockwaves[:0]
	for _, w := range g.shockwaves {
		w.radius += (w.maxRadius - w.radius) * 0.15
		w.alpha -= 0.045
		w.width *= 0.92
		if w.alpha > 0 {
			aliveWaves = append(aliveWaves, w)
		}
	}
	g.shockwaves = aliveWaves

	// 煙の更新
	aliveSmokes := g.smokes[:0]
	for _, s := range g.smokes {
		s.vx *= 0.95
		s.vy *= 0.95
		s.vy -= 0.03 // 上昇気流
		s.x += s.vx
		s.y += s.vy
		s.size += 0.35 // 拡散
		s.alpha -= s.decay
		if s.alpha > 0 {
			aliveSmokes = append(aliveSmokes, s)
		}
	}
	g.smokes = aliveSmokes

	// 火花の更新
	aliveSparks := g.sparks[:0]
	for _, p := range g.sparks {
		p.vx *= 0.96
		p.vy *= 0.96
		p.vy += 0.15
		p.x += p.vx
		p.y += p.vy
		p.alpha -= p.decay
		if p.alpha > 0 {
			aliveSparks = append(aliveSparks, p)
		}
	}
	g.sparks = aliveSparks

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{17, 17, 17, 255})

	// 1. 煙（奥）
	for _, s := range g.smokes {
		a := uint8(math.Max(0, s.alpha) * 255)
		col := color.RGBA{R: s.gray, G: s.gray, B: s.gray, A: a}
		vector.DrawFilledCircle(screen, float32(s.x), float32(s.y), s.size, col, false)
	}

	// 2. 衝撃波
	for _, w := range g.shockwaves {
		a := uint8(math.Max(0, w.alpha) * 255)
		col := color.RGBA{R: 255, G: 220, B: 170, A: a}
		vector.StrokeCircle(screen, w.x, w.y, w.radius, w.width, col, false)
	}

	// 3. 火花（手前）
	for _, p := range g.sparks {
		a := uint8(math.Max(0, p.alpha) * 255)
		col := color.RGBA{R: 255, G: p.g, B: 0, A: a}
		vector.DrawFilledCircle(screen, float32(p.x), float32(p.y), p.size, col, false)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("2D Explosion Simulator + Smoke & Shockwave (Go)")

	game := &Game{}
	game.spawnExplosion(screenWidth/2, screenHeight/2)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
