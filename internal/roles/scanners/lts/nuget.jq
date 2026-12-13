# nuget.jq: one .NET project file or Directory.Packages.props, converted to JSON
# by `yq -p=xml -o=json`, in; normalized outdated-check records out.
#
# Run:  jq -c -n --arg dir DIR --arg path DIR/App.csproj --slurpfile x manifest.json -f nuget.jq
# Project files (*.csproj, *.fsproj, *.vbproj) contribute their PackageReference
# items, Directory.Packages.props its PackageVersion items (central package
# management: the props file is the manifest). MSBuild never runs, so no property
# is evaluated: a version that is not literal, a floating or exclusive-lower-bound
# range, an item without a version (central management) or without Include, and
# an id outside [A-Za-z0-9._-]{1,100} give {skip: "..."} instead of a record. A
# range such as [1.2.3,2.0) has its lower bound as the current version. Records
# are {ecosystem: "nuget", dir, path, package, current}; the first item per id
# (case-insensitive) wins. A root that is not an object is an error, so the scan
# fails closed. Pure; valid on jq 1.6.

def arr: if . == null then [] elif type == "array" then . else [.] end;
def ver: if type == "string" then . elif type == "number" then tostring else null end;

($path | split("/") | last) as $base
| (if $base == "Directory.Packages.props" then "PackageVersion" else "PackageReference" end) as $item
| ($x[0]) as $root
| if ($root | type) != "object" or (($root.Project | type) != "object") then error("lts: " + $path + " has no Project element") else . end
| [ ($root.Project.ItemGroup | arr)[] | select(type == "object") | .[$item] | arr[]
    | select(type == "object")
    | (.["+@Include"] | ver) as $id
    | ((.["+@Version"] // .Version) | ver) as $v
    | if $id == null then empty
      elif ($id | test("^[A-Za-z0-9._-]{1,100}$") | not) then {skip: ("nuget: skip invalid package id in " + $path)}
      elif $v == null then
        (if $item == "PackageReference" and ((.["+@VersionOverride"] // .VersionOverride) == null) then empty
         else {skip: ("nuget: skip " + $id + " in " + $path + " (no literal version)")} end)
      else
        ($v | gsub("^\\s+|\\s+$"; "")) as $s
        | (if ($s | startswith("[")) then ($s | ltrimstr("[") | split(",")[0] | gsub("\\s"; "") | rtrimstr("]"))
           elif ($s | test("^\\(")) then ""
           else $s end) as $cur
        | if ($cur | test("^[0-9]+(\\.[0-9]+){0,3}(-[0-9A-Za-z.-]+)?(\\+[0-9A-Za-z.-]+)?$") | not)
          then {skip: ("nuget: skip " + $id + " " + ($s | .[0:60]) + " in " + $path + " (version is not a literal lower bound)")}
          else {ecosystem: "nuget", dir: $dir, path: $path, package: $id, current: $cur}
          end
      end ]
| (reduce .[] as $r ({seen: {}, out: []};
      if $r.skip != null then .out += [$r]
      elif .seen[$r.package | ascii_downcase] then .
      else .seen[$r.package | ascii_downcase] = true | .out += [$r] end)
   | .out)[]
