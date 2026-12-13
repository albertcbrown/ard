# maven.jq: one pom.xml (as yq's XML-to-JSON output) in, dependency records out.
#
# Run:  jq -c -n --arg dir . --arg path pom.xml --slurpfile in pom.json -f maven.jq
# $in[0] is `yq -p xml -o json` of the pom. Emits one
# {ecosystem: "maven", dir, path, package: "group:artifact", current} per direct
# dependency in <dependencies>, and {skip: "<reason>"} for one whose version
# cannot be read (missing, a range, a property this pom does not define).
# Properties come from the same pom's <properties> plus project.version and
# project.groupId; no parent pom or BOM is resolved. dependencyManagement,
# build plugins, profiles and scope=import are not direct dependencies and are
# ignored. Pure; valid on jq 1.6.

def str: if type == "string" then gsub("^\\s+|\\s+$"; "") else null end;
def arr: if type == "array" then . elif . == null then [] else [.] end;

(if ($in[0].project | type) == "object" then $in[0].project else error("not a pom: no <project> element") end) as $p
| ((($p.properties // {}) | if type == "object" then . else {} end)
    | with_entries(select(.value | type == "string"))
    + {"project.version": ($p.version | str // ""), "project.groupId": ($p.groupId | str // "")}) as $props
| def subst: . as $s | reduce range(0; 5) as $_ ($s;
    gsub("\\$\\{(?<k>[^}]*)\\}"; .k as $k | ($props[$k] // ("${" + $k + "}"))));
  ($p.dependencies | if type == "object" then .dependency else null end | arr)[]
| select(type == "object")
| select((.scope | str) != "import")
| ((.groupId | str // "" | subst)) as $g
| ((.artifactId | str // "" | subst)) as $a
| (.version | str) as $raw
| ($g + ":" + $a) as $name
| if $g == "" or $a == "" then {skip: ($path + ": a dependency has no groupId or artifactId")}
  elif $raw == null or $raw == "" then {skip: ($path + ": " + $name + " has no version here (managed by a parent pom or BOM)")}
  else
    ($raw | subst) as $v
    | if ($v | test("\\$\\{")) then {skip: ($path + ": " + $name + " version " + $raw + " is not defined in this pom")}
      elif ($v | test("^[\\[(]|,|^(LATEST|RELEASE)$")) then {skip: ($path + ": " + $name + " version " + $v + " is a range")}
      else {ecosystem: "maven", dir: $dir, path: $path, package: $name, current: $v} end
  end
