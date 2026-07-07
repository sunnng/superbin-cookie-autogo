//go:build !cgo

// type_wrapper_compat.go provides stub definitions for the helpers normally
// declared in type_wrapper.go. type_wrapper.go imports "C" and is excluded
// when CGO is disabled, which causes internal/number.go to fail compilation
// because it references ReinterpretCast.
//
// This file is only active when CGO is disabled. The definitions are minimal
// Go stubs: they let the imgui/internal package compile on pure-Go builds
// while the real C-backed helpers in type_wrapper.go are used for CGO-enabled
// Android builds.
package internal

import "unsafe"

// ReinterpretCast acts exactly like C++'s reinterpret_cast.
// Intended use is to convert packageA.C.MyType to packageB.C.MyType.
// THIS IS HIGHLY UNSAFE (even more than Go's unsafe package) AND NOT RECOMMENDED TO USE OUTSIDE CIMGUI.
func ReinterpretCast[RET, SRC any](src SRC) RET {
	return *(*RET)(unsafe.Pointer(&src))
}
