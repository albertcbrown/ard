---
role: engineer
status: done
attempt: 1
---
Adds tests for the three functions the missing-tests scanner reported in internal/setupcmd: Conversion.GoString, DefaultKeyPath and CreateApp. This is a test-only change.

## Changes
- internal/setupcmd/convert_test.go (new): TestConversionGoString checks the redacted output of GoString and of %#v.
- internal/setupcmd/keyfile_test.go (new): TestDefaultKeyPath checks the path with HOME set, and the --key-file error with HOME empty. It skips that case if UserHomeDir still succeeds.
- internal/setupcmd/createapp_test.go: TestCreateAppExported calls CreateApp with a cancelled context. The owner lookup fails before any network use, so the test stays offline.

## Testing
Ran `go test -coverpkg=./... ./internal/setupcmd/`, which passes. Also ran gofmt and go vet, which report nothing.

## Open issues
None.
