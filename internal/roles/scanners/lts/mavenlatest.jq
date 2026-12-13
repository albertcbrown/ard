# mavenlatest.jq: dependency records plus Maven Central metadata in, records for
# outdated.jq out.
#
# Run:  jq -c -n --slurpfile deps deps.jsonl --slurpfile meta meta.json -f mavenlatest.jq
# $deps holds maven.jq / gradle.jq records (skip records pass through).
# $meta[0] is one object: "group:artifact" -> `yq -p xml -o json` of that
# artifact's maven-metadata.xml. Pre-releases (alpha, beta, rc, cr, m<N>,
# milestone, snapshot, preview, ea, dev, pre, b<N>) are ignored. The latest is
# <release> when that is stable, else the highest stable version by a
# numeric-aware comparison (list order is not trusted). Errors when an artifact
# has no stable version, so the scan fails closed. Emits
# {ecosystem, dir, path, package, current, latest, major, blocked: false} only
# when latest is newer than current. Pure; valid on jq 1.6.

def num: if test("^[0-9]+$") then tonumber else . end;
def key: ascii_downcase
  | sub("([.-](jre|android|final|release))+$"; "")
  | [splits("[._-]")] | map(num)
  | . + [range(0; 10) | 0];
def numeric: test("^[0-9]");
def pre: ascii_downcase | test("(^|[.\\-_0-9])(alpha|beta|rc|cr|milestone|snapshot|preview|ea|dev|pre)([0-9.\\-_]|$)")
  or test("[.\\-_](m|b)[0-9]+([.\\-_]|$)");
def stable: numeric and (pre | not);
def major: (capture("^(?<n>[0-9]+)") | .n | tonumber) // 0;

$meta[0] as $m
| $deps[]
| if .skip != null then .
  else
    . as $d
    | ($m[$d.package].metadata.versioning // null) as $v
    | if ($v | type) != "object" then error("lts: no versioning in Maven Central metadata for " + $d.package) else
      ([($v.versions | if type == "object" then .version else null end) | if type == "array" then .[] elif type == "string" then . else empty end
        | strings | select(stable)]) as $cands
      | (if ($v.release | type) == "string" and ($v.release | stable) then $v.release
         elif ($cands | length) > 0 then ($cands | max_by(key))
         else error("lts: no stable version in Maven Central metadata for " + $d.package) end) as $lat
      | if ($d.current | numeric | not) then {skip: ($d.path + ": " + $d.package + " version " + $d.current + " cannot be compared")}
        elif ($lat | key) > ($d.current | key)
        then {ecosystem: $d.ecosystem, dir: $d.dir, path: $d.path, package: $d.package, current: $d.current, latest: $lat,
              major: (($lat | major) > ($d.current | major)), blocked: false}
        else empty end
    end
  end
