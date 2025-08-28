package raylib

import (
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	dll = syscall.MustLoadDLL("./lib/raylib.dll")
)

var (
	initWindow        = dll.MustFindProc("InitWindow")
	closeWindow       = dll.MustFindProc("CloseWindow")
	windowShouldClose = dll.MustFindProc("WindowShouldClose")
	beginDrawing      = dll.MustFindProc("BeginDrawing")
	endDrawing        = dll.MustFindProc("EndDrawing")
	clearBackground   = dll.MustFindProc("ClearBackground")
	drawText          = dll.MustFindProc("DrawText")
	setTargetFPS      = dll.MustFindProc("SetTargetFPS")
	drawFPS           = dll.MustFindProc("DrawFPS")
	isKeyDown         = dll.MustFindProc("IsKeyDown")
	drawCircleV       = dll.MustFindProc("DrawCircleV")
)

func init() {
	runtime.LockOSThread()
}

// Initialize window and OpenGL context
func InitWindow(width, height int, title string) {
	titlePtr := stringToCStrOptimized(title)
	syscall.SyscallN(initWindow.Addr(), uintptr(width), uintptr(height), titlePtr)
}

// Close window and unload OpenGL context
func CloseWindow() {
	syscall.SyscallN(closeWindow.Addr())
}

// Check if application should close (KEY_ESCAPE pressed or windows close icon clicked)
func WindowShouldClose() bool {
	a, _, _ := syscall.SyscallN(windowShouldClose.Addr())
	return a != 0
}

// Setup canvas (framebuffer) to start drawing
func BeginDrawing() {
	syscall.SyscallN(beginDrawing.Addr())
}

// End canvas drawing and swap buffers (double buffering)
func EndDrawing() {
	syscall.SyscallN(endDrawing.Addr())
}

// Set background color (framebuffer clear color)
func ClearBackground(color Color) {
	colorValue := uint32(color.R) | (uint32(color.G) << 8) | (uint32(color.B) << 16) | (uint32(color.A) << 24)
	syscall.SyscallN(clearBackground.Addr(), uintptr(colorValue))
}

// Draw text (using default font)
func DrawText(text string, x, y, fontSize int, color Color) {
	textPtr := stringToCStrOptimized(text)
	colorValue := uint32(color.R) | (uint32(color.G) << 8) | (uint32(color.B) << 16) | (uint32(color.A) << 24)

	syscall.SyscallN(
		drawText.Addr(),
		textPtr,
		uintptr(x),
		uintptr(y),
		uintptr(fontSize),
		uintptr(colorValue),
	)
}

var globalTextBuffer = make([]byte, 256)

func stringToCStrOptimized(s string) uintptr {
	if s == "" {
		return 0
	}
	if len(s) >= len(globalTextBuffer) {
		b := make([]byte, len(s)+1)
		copy(b, s)
		b[len(s)] = 0
		return uintptr(unsafe.Pointer(&b[0]))
	}

	copy(globalTextBuffer, s)
	globalTextBuffer[len(s)] = 0

	return uintptr(unsafe.Pointer(&globalTextBuffer[0]))
}

// Set target FPS (maximum)
func SetTargetFPS(fps int) {
	syscall.SyscallN(setTargetFPS.Addr(), uintptr(fps))
}

// Draw current FPS
func DrawFPS(x, y int) {
	syscall.SyscallN(drawFPS.Addr(), uintptr(x), uintptr(y))
}

// Check if a key is being pressed
func IsKeyDown(key KeyboardKey) bool {
	ret, _, _ := syscall.SyscallN(isKeyDown.Addr(), uintptr(key))
	return (ret & 0xFF) != 0
}

// Draw a circle
func DrawCircleV(x, y, radius float32, r, g, b, a uint8) {
	xBits := math.Float32bits(x)
	yBits := math.Float32bits(y)
	radiusBits := math.Float32bits(radius)

	posValue := uint64(xBits) | (uint64(yBits) << 32)
	colorValue := uint32(r) | (uint32(g) << 8) | (uint32(b) << 16) | (uint32(a) << 24)

	syscall.SyscallN(
		drawCircleV.Addr(),
		uintptr(posValue),
		uintptr(radiusBits),
		uintptr(colorValue),
	)
}
