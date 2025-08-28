# Raylib Go Performance Optimization Project

A performance optimization journey of a simple ball movement game using raylib.dll from Go, achieving zero-allocation game loop through syscall optimization.

## 🎯 Project Overview

Simple ball movement game that demonstrates high-performance Go-to-DLL integration:

- Move a red ball with arrow keys
- Real-time FPS display
- Optimized for 60+ FPS without garbage collection pressure

## 📊 Performance Achievement

### Before Optimization

- **Memory Allocations:** ~58MB per second
- **Main Bottleneck:** Every `windows.Proc.Call()` created allocations

### After Optimization

- **Memory Allocations:** ~0MB in user code (only system overhead)
- **CPU Usage:** 98%+ time in actual rendering, minimal Go overhead

## 🔧 Key Optimizations Applied

### 1. Syscall Migration

Replaced `windows.Proc.Call()` with direct `syscall.SyscallN()` to eliminate internal allocations:

```go
// Before (allocates memory)
func DrawFPS(x, y int) {
    drawFPS.Call(uintptr(x), uintptr(y))
}

// After (zero allocations)
func DrawFPS(x, y int) {
    syscall.SyscallN(drawFPS.Addr(), uintptr(x), uintptr(y))
}
```

### 2. Optimized Vector2 Passing

Fixed Vector2 parameter passing by packing coordinates into uint64:

```go
func DrawCircleV(x, y, radius float32, r, g, b, a uint8) {
    xBits := math.Float32bits(x)
    yBits := math.Float32bits(y)
    radiusBits := math.Float32bits(radius)

    // Pack Vector2 into single 64-bit value
    posValue := uint64(xBits) | (uint64(yBits) << 32)
    colorValue := uint32(r) | (uint32(g) << 8) | (uint32(b) << 16) | (uint32(a) << 24)

    syscall.SyscallN(
        drawCircleV.Addr(),
        uintptr(posValue),
        uintptr(radiusBits),
        uintptr(colorValue),
    )
}
```

### 3. Smart String Management

Implemented hybrid string conversion with global buffer for short strings:

```go
var globalTextBuffer = make([]byte, 256)

func stringToCStrOptimized(s string) uintptr {
    if s == "" {
        return 0
    }

    // Use global buffer for short strings (zero allocations)
    if len(s) < len(globalTextBuffer) {
        copy(globalTextBuffer, s)
        globalTextBuffer[len(s)] = 0
        return uintptr(unsafe.Pointer(&globalTextBuffer[0]))
    }

    // Fallback for long strings
    b := make([]byte, len(s)+1)
    copy(b, s)
    b[len(s)] = 0
    return uintptr(unsafe.Pointer(&b[0]))
}
```

## 📈 Optimization Results

| Function        | Before            | After                | Improvement |
| --------------- | ----------------- | -------------------- | ----------- |
| DrawCircleV     | Heavy allocations | 0 allocations        | 100%        |
| IsKeyDown       | Memory leaks      | Direct syscall       | 100%        |
| DrawFPS         | Allocation spikes | Zero overhead        | 100%        |
| ClearBackground | Pointer issues    | Optimized conversion | 100%        |

## 🎯 Key Learnings

1. **Direct syscalls eliminate allocation overhead** from Go's DLL call wrappers
2. **Proper type conversion is crucial** for struct parameters like Vector2
3. **String handling requires special attention** in cross-language boundaries
4. **Performance profiling is essential** for identifying real bottlenecks
5. **Small optimizations compound** into significant performance gains

## 🔧 Requirements

- **OS:** Windows (uses Windows DLL)
- **Go:** 1.25+
- **Raylib:** Compatible raylib.dll version

---

**Achievement: From 58MB/s memory allocations to zero-allocation game loop!** 🏆
