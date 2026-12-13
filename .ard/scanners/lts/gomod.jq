# gomod.jq: `go list -u -m -json all` output in, normalized outdated records out.
#
# Run:  jq -c -n --arg dir DIR --arg path DIR/go.mod --slurpfile gl golist.json \
#         -f gomod.jq
# $gl is the stream of JSON objects go list prints, slurped into an array.
# Keeps direct, non-main modules that have an Update. `go list -u` reports only
# updates within the same major version, so major is always false. Pure; valid
# on jq 1.6.

[ $gl[]
  | if (type != "object") or ((.Path | type) != "string") or (.Path == "") then error("lts: go list record without Path")
    else . end
  | select(.Main != true and .Indirect != true and .Update != null)
  | if ((.Version | type) != "string") or (.Version == "") or ((.Update.Version | type) != "string") or (.Update.Version == "")
    then error("lts: go list record without Version for " + .Path)
    else {ecosystem: "go", dir: $dir, path: $path, package: .Path, current: .Version, latest: .Update.Version, major: false, blocked: false} end
][]
