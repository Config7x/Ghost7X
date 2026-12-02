// Package version carries the build identity of every Ghost7X binary.
package version

// Version is the semantic version of this build. The release pipeline
// stamps it with -ldflags "-X ghost7x/internal/version.Version=...".
var Version = "0.3.5"

// Channel is "stable" or "beta" and is reported to the panel so the
// update machinery can decide what to offer an agent.
var Channel = "stable"
