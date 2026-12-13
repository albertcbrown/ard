# rubygems.jq: gem records plus rubygems.org latest.json answers in, records for
# outdated.jq out.
#
# Run:  jq -c -n --slurpfile gems gems.jsonl --slurpfile latest latest.json \
#         -f rubygems.jq
# $gems holds gemlock.jq's {ecosystem, dir, path, package, current, constraint}
# records (skip records are not passed). $latest is one object: gem name ->
# the body of /api/v1/versions/<gem>/latest.json, {"version": "x.y.z"}.
# Errors when a body has no valid version (the scan fails closed). Emits
# {ecosystem, dir, path, package, current, latest, major, blocked} only when
# latest is newer than current. blocked: the constraint is `= v` or `~> v` and
# latest does not satisfy it. Pure; valid on jq 1.6.

def segs: split(".") | map(if test("^[0-9]+$") then tonumber else 0 end);
def newer($a; $b): ($a | segs) as $x | ($b | segs) as $y
  | ([$x, $y] | map(length) | max) as $n
  | ($x + [range(0; $n) | 0])[0:$n] as $px | ($y + [range(0; $n) | 0])[0:$n] as $py
  | $px > $py;
def pad($a; $n): ($a + [range(0; $n) | 0])[0:$n];
def satisfies($v; $c):
  ([$c | capture("^(?<op>=|~>) *(?<ver>[0-9][0-9A-Za-z.]*)$")] | first) as $m
  | if $m == null then true
    else ($m.ver | segs) as $b | ($v | segs) as $x
      | ([$b, $x] | map(length) | max) as $n
      | (pad($b; $n)) as $pb | (pad($x; $n)) as $px
      | if $m.op == "=" then $px == $pb
        else (if ($b | length) <= 2 then 1 else ($b | length) - 1 end) as $k
          | ($px[0:$k] == $pb[0:$k]) and ($px >= $pb) end end;

$latest[0] as $l
| $gems[]
| . as $g
| ($l[$g.package]) as $r
| (if ($r | type) == "object" and (($r.version | type) == "string") and ($r.version | test("^[0-9]+(\\.[0-9A-Za-z]+)*$"))
   then $r.version
   else error("lts: no valid rubygems.org version for " + $g.package) end) as $lat
| select(newer($lat; $g.current))
| {ecosystem: $g.ecosystem, dir: $g.dir, path: $g.path, package: $g.package, current: $g.current, latest: $lat,
   major: (($lat | segs)[0] > ($g.current | segs)[0]),
   blocked: (satisfies($lat; $g.constraint) | not)}
