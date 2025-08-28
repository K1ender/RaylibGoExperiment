package raylib

type KeyboardKey int

const (
	KEY_NULL KeyboardKey = 0 // Key: NULL, used for no key pressed

	// Alphanumeric keys
	KEY_APOSTROPHE    KeyboardKey = 39
	KEY_COMMA         KeyboardKey = 44
	KEY_MINUS         KeyboardKey = 45
	KEY_PERIOD        KeyboardKey = 46
	KEY_SLASH         KeyboardKey = 47
	KEY_ZERO          KeyboardKey = 48
	KEY_ONE           KeyboardKey = 49
	KEY_TWO           KeyboardKey = 50
	KEY_THREE         KeyboardKey = 51
	KEY_FOUR          KeyboardKey = 52
	KEY_FIVE          KeyboardKey = 53
	KEY_SIX           KeyboardKey = 54
	KEY_SEVEN         KeyboardKey = 55
	KEY_EIGHT         KeyboardKey = 56
	KEY_NINE          KeyboardKey = 57
	KEY_SEMICOLON     KeyboardKey = 59
	KEY_EQUAL         KeyboardKey = 61
	KEY_A             KeyboardKey = 65
	KEY_B             KeyboardKey = 66
	KEY_C             KeyboardKey = 67
	KEY_D             KeyboardKey = 68
	KEY_E             KeyboardKey = 69
	KEY_F             KeyboardKey = 70
	KEY_G             KeyboardKey = 71
	KEY_H             KeyboardKey = 72
	KEY_I             KeyboardKey = 73
	KEY_J             KeyboardKey = 74
	KEY_K             KeyboardKey = 75
	KEY_L             KeyboardKey = 76
	KEY_M             KeyboardKey = 77
	KEY_N             KeyboardKey = 78
	KEY_O             KeyboardKey = 79
	KEY_P             KeyboardKey = 80
	KEY_Q             KeyboardKey = 81
	KEY_R             KeyboardKey = 82
	KEY_S             KeyboardKey = 83
	KEY_T             KeyboardKey = 84
	KEY_U             KeyboardKey = 85
	KEY_V             KeyboardKey = 86
	KEY_W             KeyboardKey = 87
	KEY_X             KeyboardKey = 88
	KEY_Y             KeyboardKey = 89
	KEY_Z             KeyboardKey = 90
	KEY_LEFT_BRACKET  KeyboardKey = 91
	KEY_BACKSLASH     KeyboardKey = 92
	KEY_RIGHT_BRACKET KeyboardKey = 93
	KEY_GRAVE         KeyboardKey = 96

	// Function keys
	KEY_SPACE         KeyboardKey = 32
	KEY_ESCAPE        KeyboardKey = 256
	KEY_ENTER         KeyboardKey = 257
	KEY_TAB           KeyboardKey = 258
	KEY_BACKSPACE     KeyboardKey = 259
	KEY_INSERT        KeyboardKey = 260
	KEY_DELETE        KeyboardKey = 261
	KEY_RIGHT         KeyboardKey = 262
	KEY_LEFT          KeyboardKey = 263
	KEY_DOWN          KeyboardKey = 264
	KEY_UP            KeyboardKey = 265
	KEY_PAGE_UP       KeyboardKey = 266
	KEY_PAGE_DOWN     KeyboardKey = 267
	KEY_HOME          KeyboardKey = 268
	KEY_END           KeyboardKey = 269
	KEY_CAPS_LOCK     KeyboardKey = 280
	KEY_SCROLL_LOCK   KeyboardKey = 281
	KEY_NUM_LOCK      KeyboardKey = 282
	KEY_PRINT_SCREEN  KeyboardKey = 283
	KEY_PAUSE         KeyboardKey = 284
	KEY_F1            KeyboardKey = 290
	KEY_F2            KeyboardKey = 291
	KEY_F3            KeyboardKey = 292
	KEY_F4            KeyboardKey = 293
	KEY_F5            KeyboardKey = 294
	KEY_F6            KeyboardKey = 295
	KEY_F7            KeyboardKey = 296
	KEY_F8            KeyboardKey = 297
	KEY_F9            KeyboardKey = 298
	KEY_F10           KeyboardKey = 299
	KEY_F11           KeyboardKey = 300
	KEY_F12           KeyboardKey = 301
	KEY_LEFT_SHIFT    KeyboardKey = 340
	KEY_LEFT_CONTROL  KeyboardKey = 341
	KEY_LEFT_ALT      KeyboardKey = 342
	KEY_LEFT_SUPER    KeyboardKey = 343
	KEY_RIGHT_SHIFT   KeyboardKey = 344
	KEY_RIGHT_CONTROL KeyboardKey = 345
	KEY_RIGHT_ALT     KeyboardKey = 346
	KEY_RIGHT_SUPER   KeyboardKey = 347
	KEY_KB_MENU       KeyboardKey = 348

	// Keypad keys
	KEY_KP_0        KeyboardKey = 320
	KEY_KP_1        KeyboardKey = 321
	KEY_KP_2        KeyboardKey = 322
	KEY_KP_3        KeyboardKey = 323
	KEY_KP_4        KeyboardKey = 324
	KEY_KP_5        KeyboardKey = 325
	KEY_KP_6        KeyboardKey = 326
	KEY_KP_7        KeyboardKey = 327
	KEY_KP_8        KeyboardKey = 328
	KEY_KP_9        KeyboardKey = 329
	KEY_KP_DECIMAL  KeyboardKey = 330
	KEY_KP_DIVIDE   KeyboardKey = 331
	KEY_KP_MULTIPLY KeyboardKey = 332
	KEY_KP_SUBTRACT KeyboardKey = 333
	KEY_KP_ADD      KeyboardKey = 334
	KEY_KP_ENTER    KeyboardKey = 335
	KEY_KP_EQUAL    KeyboardKey = 336

	// Android key buttons
	KEY_BACK        KeyboardKey = 4
	KEY_MENU        KeyboardKey = 5
	KEY_VOLUME_UP   KeyboardKey = 24
	KEY_VOLUME_DOWN KeyboardKey = 25
)
