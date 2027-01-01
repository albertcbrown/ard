---
role: license-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "go.mod"
    line: 15
    severity: info
    message: |
      gopsutil v4.26.12 bundles host/freebsd_headers/utxdb.h, tagged BSD-2-Clause-FreeBSD; not new in this upgrade.
      The module LICENSE is BSD-3-Clause. The header's tag uses a deprecated SPDX identifier
      that is not listed verbatim on the allowlist. The license text read in that header is the
      two-clause BSD grant (BSD-2-Clause is listed), and v4.26.11 carries the same tag.
      No change is needed for this pull request.
---
The one upgraded dependency, github.com/shirou/gopsutil/v4, is BSD-3-Clause, which is on the allowlist. Approved.

## Checks
- Allowlist: the role directory file (`$ARD_ROLE_DIR/allowlist.txt`), 11 entries.
- go-licenses is not on PATH, so it was skipped and the fallback was used.
- `go mod download -json github.com/shirou/gopsutil/v4@v4.26.12`: the reported checksum matches the added go.sum line. Read its LICENSE, which has the BSD-3-Clause text for gopsutil and for the code copied from Go's `encoding/binary`.
- The LICENSE file is identical to the one in v4.26.11.
- Searched the module for SPDX tags: BSD-3-Clause apart from the one header noted in the finding.
- go.mod changes no other require line.

## Dependencies
| name | version | license | source | allowed |
|---|---|---|---|---|
| github.com/shirou/gopsutil/v4 | v4.26.12 | BSD-3-Clause | module LICENSE file | yes |
