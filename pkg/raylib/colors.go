package raylib

type Color struct {
	R, G, B, A uint8
}

var (
	LightGray  = Color{R: 200, G: 200, B: 200, A: 255} // Light Gray
	Gray       = Color{R: 130, G: 130, B: 130, A: 255} // Gray
	DarkGray   = Color{R: 80, G: 80, B: 80, A: 255}    // Dark Gray
	Yellow     = Color{R: 253, G: 249, B: 0, A: 255}   // Yellow
	Gold       = Color{R: 255, G: 203, B: 0, A: 255}   // Gold
	Orange     = Color{R: 255, G: 161, B: 0, A: 255}   // Orange
	Pink       = Color{R: 255, G: 109, B: 194, A: 255} // Pink
	Red        = Color{R: 230, G: 41, B: 55, A: 255}   // Red
	Maroon     = Color{R: 190, G: 33, B: 55, A: 255}   // Maroon
	Green      = Color{R: 0, G: 228, B: 48, A: 255}    // Green
	Lime       = Color{R: 0, G: 158, B: 47, A: 255}    // Lime
	DarkGreen  = Color{R: 0, G: 117, B: 44, A: 255}    // Dark Green
	SkyBlue    = Color{R: 102, G: 191, B: 255, A: 255} // Sky Blue
	Blue       = Color{R: 0, G: 121, B: 241, A: 255}   // Blue
	DarkBlue   = Color{R: 0, G: 82, B: 172, A: 255}    // Dark Blue
	Purple     = Color{R: 200, G: 122, B: 255, A: 255} // Purple
	Violet     = Color{R: 135, G: 60, B: 190, A: 255}  // Violet
	DarkPurple = Color{R: 112, G: 31, B: 126, A: 255}  // Dark Purple
	Beige      = Color{R: 211, G: 176, B: 131, A: 255} // Beige
	Brown      = Color{R: 127, G: 106, B: 79, A: 255}  // Brown
	DarkBrown  = Color{R: 76, G: 63, B: 47, A: 255}    // Dark Brown
	White      = Color{R: 255, G: 255, B: 255, A: 255} // White
	Black      = Color{R: 0, G: 0, B: 0, A: 255}       // Black
	Blank      = Color{R: 0, G: 0, B: 0, A: 0}         // Blank (Transparent)
	Magenta    = Color{R: 255, G: 0, B: 255, A: 255}   // Magenta
	RayWhite   = Color{R: 245, G: 245, B: 245, A: 255} // My own White (raylib logo)
)
