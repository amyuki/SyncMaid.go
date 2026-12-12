package ui

import (
	"embed"
	"encoding/json"
	"strings"

	"syncmaid/internal/buildinfo"
)

// Assets holds embedded resources passed from main.go.
type Assets struct {
	Locales  embed.FS
	Icons    embed.FS
	AppIcon  []byte
	MygoJSON []byte
}

// Main runs the SyncMaid application and returns the process exit code.
func Main(assets Assets) int {
	return runApp(assets)
}

func resolveAppVersion(mygoJSON []byte) string {
	var manifest struct {
		Version string `json:"version"`
	}
	if len(mygoJSON) > 0 {
		_ = json.Unmarshal(mygoJSON, &manifest)
	}
	fallback := strings.TrimSpace(manifest.Version)
	if fallback == "" {
		fallback = "0.2.0"
	}
	return buildinfo.Resolve(fallback).Display()
}
