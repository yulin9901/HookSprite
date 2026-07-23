package bundle

import "embed"

//go:embed files/* files/assets/*
var Files embed.FS
