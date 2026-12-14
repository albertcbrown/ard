# npm.jq: package-manager "outdated" output in, normalized records out (one JSON
# line per outdated direct dependency) for outdated.jq.
#
# Run:  jq -c -n --arg dir D --arg path D/package.json \
#          --slurpfile o outdated.json --slurpfile m package.json -f npm.jq
# $o is the tool's stdout, slurped. Two shapes are accepted:
#   - one object keyed by package name with current, wanted and latest
#     (`pnpm outdated --format json`; the scanner builds the same shape for
#     npm from package-lock.json and the registry);
#   - yarn classic's `yarn outdated --json` stream, whose {"type":"table"}
#     record has data.body rows [name, current, wanted, latest, type, url].
# An empty $o means nothing is outdated. Anything else is an error, so the scan
# fails closed. Only names declared in dependencies, devDependencies,
# optionalDependencies or peerDependencies of $m are kept; rows with no usable
# current or latest version are skipped. major: the latest major is above the
# current one. blocked: the manifest's range does not allow latest.
# Pure; valid on jq 1.6.

def declared:
  [ $m[0] | (.dependencies, .devDependencies, .optionalDependencies, .peerDependencies)
    | objects | keys[] ];
def str: if . == null then "" else tostring end;
def major: capture("^[^0-9]*(?<n>[0-9]+)") | .n | tonumber;
def rows:
  if ($o | length) == 0 then []
  elif ($o | all(type == "object" and has("type") and has("data"))) then
    [ $o[] | select(.type == "table") | .data.body[]?
      | {package: (.[0] | str), current: (.[1] | str), wanted: (.[2] | str), latest: (.[3] | str)} ]
  elif ($o | length) == 1 and ($o[0] | type) == "object" and ($o[0] | all(.[]; type == "object")) then
    [ $o[0] | to_entries[]
      | {package: .key, current: (.value.current | str), wanted: (.value.wanted | str), latest: (.value.latest | str)} ]
  else error("unexpected outdated output") end;

declared as $names
| rows[]
| select(.package as $p | $names | index($p) != null)
| select((.current | test("^[0-9]")) and (.latest | test("^[0-9]")) and .current != .latest)
| { ecosystem: "npm", dir: $dir, path: $path, package: .package,
    current: .current, latest: .latest,
    major: ((try (.latest | major) catch 0) > (try (.current | major) catch 0)),
    blocked: (.wanted != "" and .wanted != .latest) }
