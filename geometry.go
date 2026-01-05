package main

import "math"

// MAIN FORMULA
func project(v vec3) vec2 {
	return vec2{
		x: v.x / v.z,
		y: v.y / v.z,
	}
}

type vec2 struct {
	x, y float64
}

func (v vec2) add(dv vec2) vec2 {
	return vec2{
		x: v.x + dv.x,
		y: v.y + dv.y,
	}
}

func (v vec2) length() float64 {
	return math.Hypot(v.x, v.y)
}

func (v vec2) norm() vec2 {
	l := v.length()
	return vec2{
		x: v.x / l,
		y: v.y / l,
	}
}

type vec3 struct {
	x, y, z float64
}

func (v vec3) length() float64 {
	return math.Sqrt(v.x*v.x + v.y*v.y + v.z*v.z)
}

func (v vec3) norm() vec3 {
	l := v.length()
	return vec3{
		x: v.x / l,
		y: v.y / l,
		z: v.z / l,
	}
}

func (v vec3) scalar(a float64) vec3 {
	return vec3{
		x: v.x * a,
		y: v.y * a,
		z: v.z * a,
	}
}

func (v vec3) add(dv vec3) vec3 {
	return vec3{
		x: v.x + dv.x,
		y: v.y + dv.y,
		z: v.z + dv.z,
	}
}

func (v vec3) div(dv vec3) vec3 {
	return vec3{
		x: v.x - dv.x,
		y: v.y - dv.y,
		z: v.z - dv.z,
	}
}

func (v vec3) rotateX(angle float64) vec3 {
	sin, cos := math.Sincos(angle)
	return vec3{
		x: v.x,
		y: v.y*cos - v.z*sin,
		z: v.y*sin + v.z*cos,
	}
}

func (v vec3) rotateY(angle float64) vec3 {
	sin, cos := math.Sincos(angle)
	return vec3{
		x: v.x*cos - v.z*sin,
		y: v.y,
		z: v.x*sin + v.z*cos,
	}
}

func (v vec3) rotateZ(angle float64) vec3 {
	sin, cos := math.Sincos(angle)
	return vec3{
		x: v.x*cos - v.y*sin,
		y: v.x*sin + v.y*cos,
		z: v.z,
	}
}

type face [3]int

type object struct {
	vs []vec3
	fs []face // const
}

func (o object) clone() object {
	vs := make([]vec3, len(o.vs))
	copy(vs, o.vs)
	o.vs = vs
	return o
}
