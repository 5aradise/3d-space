package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func (g *game) updateInput() {
	g.pressedKey.w = ebiten.IsKeyPressed(ebiten.KeyW)
	g.pressedKey.a = ebiten.IsKeyPressed(ebiten.KeyA)
	g.pressedKey.s = ebiten.IsKeyPressed(ebiten.KeyS)
	g.pressedKey.d = ebiten.IsKeyPressed(ebiten.KeyD)
	g.pressedKey.space = ebiten.IsKeyPressed(ebiten.KeySpace)
	g.pressedKey.shift = ebiten.IsKeyPressed(ebiten.KeyShift)
	g.pressedKey.esc = ebiten.IsKeyPressed(ebiten.KeyEscape)
	g.pressedKey.enter = ebiten.IsKeyPressed(ebiten.KeyEnter)

	x, y := ebiten.CursorPosition()
	g.mouse = point{float32(x), float32(y)}
}
