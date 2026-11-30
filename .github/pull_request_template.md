## What and why

<!-- Describe the change and the problem it solves. Link the related issue, e.g. "Closes #12". -->

## Checklist

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...`, `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...` pass
- [ ] `go test ./...` passes, and new behaviour is covered by tests
- [ ] The README is updated if the change is visible to users (new stack, flag or option)
- [ ] The `Unreleased` section of `CHANGELOG.md` describes the change
- [ ] Changes to the Windows window or the macOS dialogs were tried on a real machine (or not applicable)
