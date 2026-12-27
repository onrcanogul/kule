// Package version holds the build version shared by kule and kulectl.
package version

// Version is set at build time with -ldflags "-X kule/internal/version.Version=...".
var Version = "dev"
