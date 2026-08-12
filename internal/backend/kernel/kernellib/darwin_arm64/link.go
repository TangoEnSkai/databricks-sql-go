//go:build cgo && databricks_kernel && darwin && arm64

// Package kernellibdarwinarm64 exists only to carry the darwin/arm64 kernel
// static archive (libdatabricks_sql_kernel.a) and the cgo link directive that
// pulls it into the final binary. It is a nested per-platform module (its own
// go.mod), imported for its link side-effect by the kernel package's
// cgo_darwin.go shim under a matching build constraint. Nothing here is called
// at run time — the exported symbols the kernel package needs come from the .a
// via the LDFLAGS below.
//
// Why a separate module: committing the ~62 MB archive here (rather than in the
// kernel package's own module) means a `go get`/`go build` for a NON-darwin
// platform never downloads this archive — Go only fetches a module's zip when
// the build compiles one of its files, and this file is constrained to
// darwin/arm64 + `databricks_kernel`. A pure-Go Thrift build (no tag) or a
// linux build pulls nothing from here. See the repo README.
//
// Darwin link specifics (same as the previous non-nested cgo_darwin.go):
//   - Apple's ld64 does NOT accept the GNU `-l:<file>.a` extension, so the
//     archive is passed as a positional input by absolute ${SRCDIR} path.
//   - -lc++ (not -lstdc++) is the macOS C++ runtime; @loader_path keeps any
//     dynamic reference resolvable relative to the built binary.
package kernellibdarwinarm64

/*
#cgo LDFLAGS: ${SRCDIR}/libdatabricks_sql_kernel.a -lc++ -lm -Wl,-rpath,@loader_path
*/
import "C"
