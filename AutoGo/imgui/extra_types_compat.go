//go:build !cgo

// extra_types_compat.go provides stub definitions for the types normally
// declared in extra_types.go. extra_types.go imports "C" and is excluded when
// CGO is disabled, which causes vector_helpers.go to fail compilation because
// it references Vec2 and Vec4.
//
// This file is only active when CGO is disabled. The definitions are minimal
// Go stubs: they let the imgui package compile on pure-Go builds while the
// real C-backed implementations in extra_types.go are used for CGO-enabled
// Android builds.
package imgui

import "image/color"

// Wchar is a stub for the imgui wchar type.
type Wchar = uint

// Vec2 represents a 2D vector.
type Vec2 struct {
	X float32
	Y float32
}

// NewVec2 creates a new Vec2.
func NewVec2(x, y float32) Vec2 {
	return Vec2{X: x, Y: y}
}

// Vec4 represents a 4D vector.
type Vec4 struct {
	X float32
	Y float32
	Z float32
	W float32
}

// NewVec4 creates a new Vec4.
func NewVec4(r, g, b, a float32) Vec4 {
	return Vec4{X: r, Y: g, Z: b, W: a}
}

// Color wraps a Vec4 color value.
type Color struct {
	FieldValue Vec4
}

// NewColor creates a new Color.
func NewColor(r, g, b, a float32) Color {
	return Color{
		FieldValue: Vec4{
			X: r,
			Y: g,
			Z: b,
			W: a,
		},
	}
}

// NewColorFromPacked creates a Color from a packed 32-bit value.
func NewColorFromPacked(v uint32) Color {
	return NewColor(
		float32(0xff&(v>>0))/255,
		float32(0xff&(v>>8))/255,
		float32(0xff&(v>>16))/255,
		float32(0xff&(v>>24))/255,
	)
}

// NewColorFromColor creates a Color from a Go color.Color.
func NewColorFromColor(c color.Color) Color {
	nc := color.NRGBAModel.Convert(c).(color.NRGBA)
	return NewColor(
		float32(nc.R)/0xffff,
		float32(nc.G)/0xffff,
		float32(nc.B)/0xffff,
		float32(nc.A)/0xffff,
	)
}

func colorComponent(v float32) uint8 {
	r := int(v*255 + 0.5)
	if r < 0 {
		return 0
	}
	if r > 255 {
		return 255
	}
	return uint8(r)
}

// Pack returns the color as a packed 32-bit value.
func (i Color) Pack() uint32 {
	return uint32(colorComponent(i.FieldValue.X))<<0 |
		uint32(colorComponent(i.FieldValue.Y))<<8 |
		uint32(colorComponent(i.FieldValue.Z))<<16 |
		uint32(colorComponent(i.FieldValue.W))<<24
}

// Color returns the color as a Go color.Color.
func (i Color) Color() color.Color {
	return color.NRGBA{
		R: colorComponent(i.FieldValue.X),
		G: colorComponent(i.FieldValue.Y),
		B: colorComponent(i.FieldValue.Z),
		A: colorComponent(i.FieldValue.W),
	}
}

// Rect represents an axis-aligned rectangle using two Vec2 points.
type Rect struct {
	Min Vec2
	Max Vec2
}
