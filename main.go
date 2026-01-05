package main

import (
	"fmt"
	"image/color"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	bgColor = color.Black
	fgColor = color.White
)

func main() {
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetCursorMode(ebiten.CursorModeCaptured)
	ebiten.SetWindowTitle("The Game")

	cube1, cube2 := cube.clone(), cube.clone()
	for i, v := range cube2.vs {
		cube1.vs[i] = v.add(vec3{x: 2})
	}
	for i, v := range cube2.vs {
		cube2.vs[i] = v.add(vec3{x: -2})
	}

	err := ebiten.RunGame(newGame(
		vec3{z: 2}, vec2{x: math.Pi},
		[]object{penger, cube1, cube2},
		1, 1000),
	)
	if err != nil {
		fmt.Println("Unexpected error:", err)
		os.Exit(1)
	}
}
