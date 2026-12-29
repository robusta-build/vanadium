// Package version — the version of Vanadium of the executable, linked in by cmd/build.
//
// Design: vanadium/features/agent-iteration-3/version-key/version-key.design.md
// Requirements: R-VERSIONKEY-01, R-VERSIONKEY-61, R-VERSIONKEY-63
//
// Design: vanadium/features/vanadium-rename/plugin-names/plugin-names.design.md
// Requirements: R-PLUGIN_NAMES-42
//
// Design: vanadium/features/vanadium-rename/executable-formats/executable-formats.design.md
// Requirements: R-EXECUTABLE_FORMATS-02, R-EXECUTABLE_FORMATS-04, R-EXECUTABLE_FORMATS-61
//
// Design: vanadium/features/vanadium-rename/former-names-purge/former-names-purge.design.md
// Requirements: R-FORMER_NAMES_PURGE-41
package version

// Version is semver without the v of the tag: "0.1.0-rc.3".
type Version = string

// Key is the name of the key that opens the YAML documents the Go writes.
const Key = "vanadium"

// Dev is the version of an executable built outside a tag.
const Dev Version = "0.0.0-dev"

// version is set at link time with -X; the initializer must stay a constant.
var version = Dev

// Current is the version cmd/build linked in, Dev when none; never empty.
func Current() Version {
	if version == "" {
		return Dev
	}
	return version
}
