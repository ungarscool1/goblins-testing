# goblins-testing
Repo used to test ungarscool1/goblins

## Conformance

`conformance/check.sh` checks that `main.go` routes `"/health"`. It prints `conformance passed` on success; otherwise it prints `main.go must route /health` and exits with status 1.

Run it from the repository root:

```sh
sh conformance/check.sh
```

CI runs the same script as the `conformance` check in `.goblins/validation.yaml`.
