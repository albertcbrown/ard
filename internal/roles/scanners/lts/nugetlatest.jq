# nugetlatest.jq: nuget.jq records and NuGet flat-container listings in, outdated
# records out.
#
# Run:  jq -c -n --slurpfile recs records.jsonl --slurpfile idx index.json -f nugetlatest.jq
# $recs holds the {ecosystem, dir, path, package, current} records (no skips);
# $idx[0] maps each lowercase package id to the body of
# https://api.nuget.org/v3-flatcontainer/<id>/index.json ({versions: [...]}).
# latest is the highest version without a pre-release label (anything with "-"),
# compared on its dotted numeric segments (build metadata after "+" ignored). A
# current pre-release counts as its numeric core. Emits a record, with latest,
# major (a higher first segment) and blocked: false, only when latest is newer.
# A missing or empty listing, or one without a stable version, is an error, so
# the scan fails closed. Pure; valid on jq 1.6.

def core: split("+")[0] | split("-")[0];
def nums: core | split(".") | map(tonumber) | . + [0, 0, 0, 0] | .[0:4];

[ $recs[]
  | . as $r
  | ($idx[0][$r.package | ascii_downcase].versions) as $vs
  | if ($vs | type) != "array" or ($vs | length) == 0 or ($vs | all(type == "string") | not)
    then error("lts: no NuGet versions for " + $r.package) else . end
  | ([ $vs[] | select(contains("-") | not) ] | sort_by(nums) | last // null) as $lat
  | if $lat == null then error("lts: no stable NuGet version for " + $r.package) else . end
  | select(($lat | nums) > ($r.current | nums))
  | $r + {latest: $lat, major: (($lat | nums)[0] > ($r.current | nums)[0]), blocked: false} ][]
