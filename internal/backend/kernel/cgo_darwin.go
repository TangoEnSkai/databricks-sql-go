//go:build cgo && databricks_kernel && darwin && arm64

package kernel

// darwin/arm64 link wiring. The kernel static archive and its `#cgo LDFLAGS`
// live in a NESTED per-platform module
// (internal/backend/kernel/kernellib/darwin_arm64) so that a `go get`/`go build`
// only downloads the darwin archive when actually building for darwin/arm64 with
// the databricks_kernel tag — see that module's link.go and the repo README.
//
// This file's sole job is to import that module for its link side-effect: cgo
// collects `#cgo LDFLAGS` from every imported cgo package at final link time, so
// the blank import below is what pulls libdatabricks_sql_kernel.a into the
// binary. It carries the same build constraint as the nested link.go so the two
// are always selected (or excluded) together.
import _ "github.com/databricks/databricks-sql-go/internal/backend/kernel/kernellib/darwin_arm64"
