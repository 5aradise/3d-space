package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func newGame(camPos vec3, camDir vec2, objs []object, vel float64, sensitivity float64) *game {
	return &game{
		sensitivity: (2 * math.Pi) * (sensitivity / 1000),

		vel: vel,
		// aVel: angleVel,

		camera: camera{
			pos:     camPos,
			initDir: camDir,
		},
		objs: objs,
	}
}

type game struct {
	sensitivity float64

	vel float64
	// aVel float64

	pressedKey struct {
		w, a, s, d, space, shift bool

		esc, enter bool
	}
	mouse point

	dt float64

	camera camera
	objs   []object
}

type camera struct {
	pos vec3

	initDir vec2 // const
	dir     vec2
}

func (g *game) Update() error {
	if !g.updateDt() {
		return nil
	}
	g.updateInput()

	if g.pressedKey.esc {
		return ebiten.Termination
	}

	g.updateCamera()
	// g.updateObjects()

	return nil
}

func (g *game) updateDt() bool {
	tps := ebiten.ActualTPS()
	if tps == 0 {
		return false
	}
	g.dt = 1 / tps
	return true
}

func (g *game) updateCamera() {
	fullscreen := ebiten.IsFullscreen()
	if g.pressedKey.enter {
		fullscreen = !fullscreen
		ebiten.SetFullscreen(fullscreen)
	}

	var width, height int
	if fullscreen {
		width, height = ebiten.Monitor().Size()
	} else {
		width, height = ebiten.WindowSize()
	}
	dcam := unscreen(g.mouse, width, height)
	g.camera.dir = g.camera.initDir.add(dcam)
	g.camera.dir.x = math.Remainder(g.camera.dir.x, 2*math.Pi)
	if g.camera.dir.y > math.Phi {
		g.camera.dir.y = math.Phi
	} else if g.camera.dir.y < -math.Phi {
		g.camera.dir.y = -math.Phi
	}

	newPos := g.camera.pos
	var dxzpos vec2 // y = x
	if g.pressedKey.w {
		dxzpos.y += 1 // z
	}
	if g.pressedKey.s {
		dxzpos.y += -1 // z
	}
	if g.pressedKey.d {
		dxzpos.x += 1
	}
	if g.pressedKey.a {
		dxzpos.x += -1
	}
	if dxzpos != (vec2{}) {
		norm := dxzpos.norm()
		newPos = newPos.add(
			vec3{x: norm.x, z: norm.y}.
				rotateX(-g.camera.dir.y).
				rotateY(-g.camera.dir.x).
				scalar(g.vel * g.dt),
		)
	}
	var dypos float64
	if g.pressedKey.space {
		dypos += 1
	}
	if g.pressedKey.shift {
		dypos += -1
	}
	if dypos != 0 {
		newPos.y += dypos * (g.vel * g.dt)
	}
	g.camera.pos = newPos
}

// func (g *game) updateObjects() {
// 	ta := (2 * math.Pi) * g.aVel
// 	da := ta * g.dt

// 	for _, obj := range g.objs {
// 		for i, v := range obj.vs {
// 			obj.vs[i] = v.rotateY(da)
// 		}
// 	}
// }

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}
