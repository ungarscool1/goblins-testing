# goblins-testing
Repo used to test ungarscool1/goblins

## Conformance

`conformance/check.sh` checks that `main.go` routes `"/health"` (it greps `main.go` for that literal). It prints `conformance passed` on success, or prints `main.go must route /health` and exits 1 on failure.

Run it from the repository root, since it reads `main.go` by relative path: `sh conformance/check.sh`.

CI runs the same script as the `conformance` check in `.goblins/validation.yaml`.
