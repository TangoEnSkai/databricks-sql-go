// Nested per-platform module carrying the prebuilt darwin/arm64 kernel static
// library. It is its OWN Go module (separate go.mod) so that `go get`/`go build`
// for a given platform downloads only THAT platform's heavy archive — Go fetches
// a module's zip only when the build compiles a file from it, and link.go is
// guarded to darwin/arm64 + the databricks_kernel tag. See the repo README
// ("Cloning" / "Kernel (SEA) backend") for the full rationale and the
// `git clone --filter=blob:none` guidance for light clones.
module github.com/databricks/databricks-sql-go/internal/backend/kernel/kernellib/darwin_arm64

go 1.25.0
