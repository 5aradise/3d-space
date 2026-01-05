package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	circleR = 800

	lineWidth = 1
)

var nilPoint = point{x: float32(math.NaN()), y: float32(math.NaN())}

type point struct {
	x, y float32
}

func (p point) add(dp point) point {
	return point{
		x: p.x + dp.x,
		y: p.y + dp.y,
	}
}

func (p point) isValid() bool {
	return math.IsNaN(float64(p.x)) || math.IsNaN(float64(p.y))
}

func (g *game) Draw(screen *ebiten.Image) {
	for _, obj := range g.objs {
		for i, v := range obj.vs {
			obj.vs[i] = v.
				div(g.camera.pos).
				rotateX(-g.camera.dir.y).
				rotateY(g.camera.dir.x)
		}
		drawObject(screen, obj)
	}

	bs := screen.Bounds().Size()
	middle := point{float32(bs.X / 2), float32(bs.Y / 2)}
	drawLine(screen,
		middle.add(point{x: -10}),
		middle.add(point{x: 10}))
	drawLine(screen,
		middle.add(point{y: -10}),
		middle.add(point{y: 10}))

	ebitenutil.DebugPrint(screen, "Camera:\n"+fmrCamera(g.camera))
}

func fmrCamera(cam camera) string {
	return fmt.Sprintf(
		"Position:  x:%10f, y:%10f, z:%10f\n"+
			"Direction: x:%10f, y:%10f",
		cam.pos.x, cam.pos.y, cam.pos.z,
		cam.dir.x, cam.dir.y)
}

func drawObject(dst *ebiten.Image, obj object) {
	bs := dst.Bounds().Size()
	vs := make([]point, 0, len(obj.vs))
	for _, v := range obj.vs {
		p := nilPoint
		if v.z > 0 {
			p = screen(project(v), bs.X, bs.Y)
		}
		vs = append(vs, p)
	}

	for _, f := range obj.fs {
		drawFace(dst, vs, f)
	}
}

func drawFace(dst *ebiten.Image, vs []point, f face) {
	v0, v1, v2 := vs[f[0]], vs[f[1]], vs[f[2]]
	if v0.isValid() || v1.isValid() || v2.isValid() {
		return
	}

	drawLine(dst, v0, v1)
	drawLine(dst, v1, v2)
	drawLine(dst, v0, v2)
}

func drawLine(dst *ebiten.Image, v0, v1 point) {
	vector.StrokeLine(dst, v0.x, v0.y, v1.x, v1.y, lineWidth, fgColor, false)
}

func screen(v vec2, width, height int) point {
	center := point{
		x: float32(width) / 2,
		y: float32(height) / 2,
	}
	return point{
		x: center.x + float32(+v.x)*circleR,
		y: center.y + float32(-v.y)*circleR,
	}
}

func unscreen(p point, width, height int) vec2 {
	center := point{
		x: float32(width) / 2,
		y: float32(height) / 2,
	}
	return vec2{
		x: float64(p.x-center.x) / circleR,
		y: -float64(p.y-center.y) / circleR,
	}
}
