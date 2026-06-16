// Package web embeds the Monaco Editor assets (web/monaco/vs/*) into the
// binary so the service stays self-contained with no external CDN dependency.
//
// The assets are served under /static/monaco/* by the HTTP layer. At runtime
// the preview page loads /static/monaco/vs/loader.js and bootstraps Monaco from
// there.
package web

import "embed"

// Assets is the embedded web/ tree. Use the package-level Files() to obtain a
// http.FileSystem, or read individual paths via the fs package.
//
//go:embed all:monaco all:katex mermaid.min.js
var Assets embed.FS
