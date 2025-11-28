// Package web provides embedded static files for the Proxycon dashboard.
package web

import "embed"

// StaticFiles contains the embedded static files for the dashboard.
// The files are embedded from the static/ directory and can be served
// directly from the binary without external file dependencies.
//
//go:embed static/*
var StaticFiles embed.FS
