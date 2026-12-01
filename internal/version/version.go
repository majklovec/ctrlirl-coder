// Package version holds the single source of truth for the binary's
// version string, shared by the --version CLI flag and the system.version
// RPC method.
package version

// Version is the release version (semver). It is a var so the release
// pipeline can stamp the exact version at link time:
//
//	-ldflags "-X ctrlirl-coder/internal/version.Version=<semver>"
//
// (see Makefile VERSION, Dockerfile ARG VERSION, scripts/build-deb.sh).
// The value below is the fallback for bare builds without a stamp.
var Version = "1.7.1"
