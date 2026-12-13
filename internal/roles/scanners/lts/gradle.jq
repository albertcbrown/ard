# gradle.jq: a Gradle version catalog (gradle/libs.versions.toml) in, dependency
# records out.
#
# Run:  jq -c -n --arg dir . --arg path gradle/libs.versions.toml \
#         --slurpfile in catalog.json -f gradle.jq
# $in[0] is `yq -p toml -o json` of libs.versions.toml; only [libraries] is read
# ([plugins] and [bundles] are not dependencies). A library is "g:a:v",
# {module = "g:a", version} or {group, name, version}; version is a string,
# {ref = "name"} resolved from [versions], or a table with strictly / require /
# prefer. Emits {ecosystem: "gradle", dir, path, package, current} and
# {skip: reason} for one without a literal version. Pure; valid on jq 1.6.

def rec($name; $v):
  if ($v | type) != "string" or $v == "" then {skip: ($path + ": " + $name + " has no literal version")}
  elif ($v | test("[$+\\[\\](),*]|^latest\\.")) then {skip: ($path + ": " + $name + " version " + $v + " is dynamic")}
  else {ecosystem: "gradle", dir: $dir, path: $path, package: $name, current: $v} end;

def catalog:
  ($in[0] // {}) as $c
  | (($c.versions // {}) | if type == "object" then . else {} end) as $vers
  | def lit: if type == "string" then .
      elif type == "object" then
        (if (.ref | type) == "string" then ($vers[.ref] | if type == "object" then (.strictly // .require // .prefer) else . end)
         else (.strictly // .require // .prefer) end)
      else null end;
    (($c.libraries // {}) | if type == "object" then . else {} end) | to_entries[]
    | .key as $alias | .value as $l
    | if ($l | type) == "string" then
        ($l | split(":")) as $x
        | if ($x | length) >= 3 then rec($x[0] + ":" + $x[1]; $x[2])
          else {skip: ($path + ": " + $alias + " has no literal version")} end
      elif ($l | type) == "object" then
        (if ($l.module | type) == "string" then $l.module
         elif ($l.group | type) == "string" and ($l.name | type) == "string" then $l.group + ":" + $l.name
         else null end) as $name
        | if $name == null then {skip: ($path + ": " + $alias + " has no module or group and name")}
          else rec($name; ($l.version | lit)) end
      else {skip: ($path + ": " + $alias + " is not a library declaration")} end;

catalog
