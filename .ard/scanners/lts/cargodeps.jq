# cargodeps.jq: a Cargo.toml (and Cargo.lock) as data in, candidate records out.
#
# Run:  jq -c -n --arg dir DIR --arg path DIR/Cargo.toml --slurpfile m manifest.json \
#         --slurpfile lock lock.json -f cargodeps.jq
# $m[0] is `yq -p toml -o json` of the manifest; $lock[0] is the same for the
# nearest Cargo.lock, or {} when there is none. Reads [dependencies],
# [dev-dependencies] and [build-dependencies], the same under every
# [target.*], and [workspace.dependencies] (they belong to the directory that
# holds the [workspace] table). Emits {dir, path, package, req, current} per
# distinct crate, or {skip: "..."} for path / git dependencies and requirements
# without a usable version. `workspace = true` entries are dropped (the root's
# [workspace.dependencies] covers them). An alternate registry, a crate name
# that cannot be part of an index URL, or an entry without a version is an
# error, so the scan fails closed. current is the highest registry version in
# Cargo.lock that matches the requirement's first comparator under Cargo's caret
# rule (same major; for 0.x also the same minor; for 0.0.x the same patch),
# else the requirement's first comparator without its operator.
# Pure; valid on jq 1.6.

def sv: sub("[-+].*$"; "") | split(".") | map(tonumber? // 0) | . + [0, 0, 0] | .[0:3];
def sections: ["dependencies", "dev-dependencies", "build-dependencies"];
def tables($t): ($t // {}) as $t
  | (if ($t | type) != "object" then error("lts: " + $path + ": not a Cargo manifest") else . end)
  | [ (sections[] as $s | $t[$s] // empty),
      (($t.target // {}) | to_entries[] | .value as $v | sections[] as $s | $v[$s] // empty),
      (($t.workspace // {}).dependencies // empty) ];
def first_cmp: split(",")[0] | sub("^[\\s^~=<>]+"; "") | sub("\\s+$"; "");

$m[0] as $man
| ($lock[0] // {}) as $lk
| [ tables($man)[] | to_entries[] ]
| map(
    .key as $key | .value as $v
    | (if ($v | type) == "string" then {version: $v}
       elif ($v | type) == "object" then $v
       else error("lts: " + $path + ": cannot read dependency " + $key) end) as $t
    | ($t.package // $key) as $name
    | if ($name | type) != "string" or ($name | test("^[A-Za-z0-9_-]{1,64}$") | not)
      then error("lts: " + $path + ": invalid crate name")
      elif $t.workspace == true then empty
      elif ($t.path != null or $t.git != null) then {package: $name, skip: ($path + ": skipping " + $name + ": path/git dependency")}
      elif ($t.registry != null or $t["registry-index"] != null)
      then error("lts: " + $path + ": " + $name + " uses an alternate registry")
      elif ($t.version | type) != "string" then error("lts: " + $path + ": " + $name + " has no version")
      else {package: $name, req: $t.version} end)
| unique_by(.package)[]
| if .skip != null then {skip}
  else
    . as $d
    | ($d.req | first_cmp) as $fc
    | ([($lk.package // [])[] | select(.name == $d.package and ((.source // "") | startswith("registry+"))) | .version]) as $vs
    | (if ($fc | test("^[0-9]")) then ($fc | sv) else null end) as $p
    | ($fc | split(".") | length) as $n
    | ([$vs[] | select($p == null or (sv as $v
        | $v[0] == $p[0]
          and (if $p[0] > 0 or $n < 2 then true
               elif $p[1] > 0 or $n < 3 then $v[1] == $p[1]
               else $v[1] == 0 and $v[2] == $p[2] end)))]) as $c
    | if ($c | length) > 0 then {dir: $dir, path: $path, package: $d.package, req: $d.req, current: ($c | max_by(sv))}
      elif ($fc | test("^[0-9]")) then {dir: $dir, path: $path, package: $d.package, req: $d.req, current: $fc}
      else {skip: ($path + ": " + $d.package + " requirement " + $d.req + " has no usable version")} end
  end
