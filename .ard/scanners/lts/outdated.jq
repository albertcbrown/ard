# outdated.jq: normalized outdated-dependency records in, findings out.
#
# Run:  jq -c -n --slurpfile deps deps.jsonl -f outdated.jq
# $deps holds {ecosystem, dir, path, package, current, latest, major, blocked, note?}
# records; dir is "." for the repository root. One finding per record, sorted by
# fingerprint. The fingerprint has no versions, so an update that is still
# behind keeps its issue. Severity is medium when a newer major exists, else
# low; never high. An optional `note` string is shown in the body. Untrusted text is cleaned, capped and shown in code spans.
# Pure; valid on jq 1.6.

def clean: gsub("[\\x00-\\x1f\\x7f]"; " ") | gsub("`"; "") | .[0:200];

[ $deps[]
  | (.ecosystem | clean) as $eco
  | (.dir | clean) as $dir
  | (.path | clean) as $path
  | (.package | clean) as $pkg
  | (.current | clean) as $cur
  | (.latest | clean) as $lat
  | { fingerprint: ("outdated:" + $eco + ":" + $dir + ":" + $pkg),
      group: ($eco + ":" + $dir),
      title: ($pkg + " " + $cur + " → " + $lat + " (" + $path + ")"),
      severity: (if .major == true then "medium" else "low" end),
      files: [$path],
      body: ("Direct dependency `" + $pkg + "` is at `" + $cur + "`; the latest release is `" + $lat + "` (" + $eco + ", `" + $path + "`).\n"
             + (if .blocked == true then "The manifest's own constraint blocks the latest release.\n" else "" end)
             + (if .major == true then "A newer major version exists.\n" else "" end)
             + (if (.note | type) == "string" then (.note | clean) + "\n" else "" end)) } ]
| sort_by(.fingerprint)[]
