# composer-packagist.jq: one Packagist p2 response and a composer.json constraint
# in, one normalized outdated record (or a skip record, or nothing) out.
#
# Run:  jq -c -n --arg dir DIR --arg path DIR/composer.json --arg name VENDOR/NAME \
#         --arg constraint '^10.2' --slurpfile pk packagist.json -f composer-packagist.jq
# $pk[0] is the body of https://repo.packagist.org/p2/<vendor>/<name>.json:
# .packages[$name] is an array of {version, version_normalized}, newest first.
# latest is the first entry that is not a dev branch, alpha, beta, RC or a/b
# pre-release. current is the first dotted number sequence of the constraint (the
# lower bound for ^, ~ and >=); a constraint without one (*, dev-main, @dev)
# yields {skip: "..."}. Emits only when latest is newer than current. major and
# blocked are both true when latest has a higher major version than current.
# Errors when the response has no usable version, so the scan fails closed.
# Pure; valid on jq 1.6.

def unstable: test("(^dev-|-dev$|-(alpha|beta|rc|a|b)[0-9.]*$|-(alpha|beta|rc|a|b)[0-9]*[.-])"; "i");
def nums: ltrimstr("v") | split(".") | map(tonumber? // 0);
def cmpv($a; $b): ($a + [0, 0, 0, 0]) as $x | ($b + [0, 0, 0, 0]) as $y | [$x[0:4], $y[0:4]] | if .[0] > .[1] then 1 elif .[0] < .[1] then -1 else 0 end;

($pk[0].packages[$name] // []) as $vs
| if ($vs | type) != "array" or ($vs | length) == 0 then error("lts: no Packagist versions for " + $name) else . end
| ([ $vs[] | select((.version | type) == "string" and (.version_normalized | type) == "string" and (.version_normalized | unstable | not)) ] | first // null) as $lat
| if $lat == null then error("lts: no stable Packagist version for " + $name)
  elif ($constraint | test("^dev-|^\\s*$")) or ($constraint | test("[0-9]+(\\.[0-9]+)*") | not) then {skip: ("composer: skip " + $name + " " + $constraint + " (no version in constraint)")}
  else
    ($constraint | capture("(?<n>[0-9]+(\\.[0-9]+)*)").n) as $cur
    | ($lat.version | nums) as $ln
    | ($cur | nums) as $cn
    | if cmpv($ln; $cn) > 0
      then {ecosystem: "composer", dir: $dir, path: $path, package: $name, current: $cur, latest: $lat.version,
            major: ($ln[0] > $cn[0]), blocked: ($ln[0] > $cn[0])}
      else empty end
  end
