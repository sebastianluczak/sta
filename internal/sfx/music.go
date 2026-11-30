package sfx

import _ "embed"

// MainTheme is the game's background music, an Ogg Vorbis file.
//
//go:embed music/main_theme.ogg
var MainTheme []byte
