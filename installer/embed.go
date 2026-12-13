package main

import "embed"

//go:embed embedded/patcher.js embedded/preload.js embedded/renderer.js embedded/renderer.css
var embeddedFiles embed.FS
