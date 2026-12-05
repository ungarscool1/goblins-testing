# goblins-testing
Repo used to test ungarscool1/goblins

## Conformance

`conformance/check.sh` checks that `main.go` routes `"/health"`.

Run it from the repository root:

```sh
sh conformance/check.sh
```

A passing run prints `conformance passed`. A failing run prints `main.go must route /health` and exits with status 1.

CI runs the same script as the `conformance` check in `.goblins/validation.yaml`.
