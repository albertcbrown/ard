# npmlock.jq: the direct dependencies of a package.json that the scanner looks
# up in the registry, one {name, current, range} line each.
#
# Run:  jq -c -n --arg rel REL --argjson lockless BOOL \
#          --slurpfile m package.json --slurpfile l package-lock.json -f npmlock.jq
# REL is the manifest directory relative to the lockfile's ("" when equal).
# With a lockfile, current is the installed version it records (the nested
# REL/node_modules entry wins over the hoisted one; v1 lockfiles use
# .dependencies); a name the lockfile does not record is skipped. With none
# ($l is empty, lockless true), current is the declared range when that is a
# plain version, optionally with a ^ or ~ prefix. Only registry names and
# registry specs are kept: aliases, git, file, link, workspace and URL specs
# (anything with ":" or "/") and invalid names never reach a command line.
# Pure; valid on jq 1.6.

def locked($n):
  ( if ($l | length) == 0 then null
    else $l[0] as $lk
    | ( ($lk.packages // {})[(if $rel == "" then "" else $rel + "/" end) + "node_modules/" + $n].version
        // ($lk.packages // {})["node_modules/" + $n].version
        // ($lk.dependencies // {})[$n].version ) end );

$m[0] as $pj
| [ ($pj.dependencies, $pj.devDependencies, $pj.optionalDependencies, $pj.peerDependencies)
    | objects | to_entries[] ]
| unique_by(.key)[]
| select(.key | test("^(@[a-z0-9~._-]+/)?[a-z0-9~][a-z0-9~._-]*$"))
| select(.value | type == "string" and (test("[:/]") | not))
| { name: .key, range: .value,
    current: (if $lockless then (.value | capture("^[\\^~]?(?<v>[0-9]+\\.[0-9]+\\.[0-9]+)$") | .v) else locked(.key) end) }
| select(.current != null)
| {name, current, range}
