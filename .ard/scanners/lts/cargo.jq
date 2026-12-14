# cargo.jq: cargodeps.jq records plus crates.io sparse index data in, records for
# outdated.jq out.
#
# Run:  jq -c -n --slurpfile deps cg.jsonl --slurpfile idx crates.json -f cargo.jq
# $idx[0] is one object: lower-case crate name -> array of the index lines
# ({vers, yanked, ...}). Yanked and pre-release versions are ignored; the latest
# is the greatest remaining version by numeric (major, minor, patch) order, as
# the index is not sorted. Errors when a crate has no eligible version, so the
# scan fails closed. skip records pass through. Emits {ecosystem: "cargo", dir,
# path, package, current, latest, major, blocked} only when latest is newer than
# current. major follows Cargo's semver rule: for 0.x a new minor counts, for
# 0.0.x any other patch. blocked is true when the requirement excludes latest;
# a requirement this program cannot parse is never reported as blocking.
# Pure; valid on jq 1.6.

def sv: sub("[-+].*$"; "") | split(".") | map(tonumber? // 0) | . + [0, 0, 0] | .[0:3];
def newmajor($c; $l):
  if $l[0] > $c[0] then true
  elif $c[0] > 0 then false
  elif $l[1] > $c[1] then true
  elif $c[1] > 0 then false
  else $l[2] != $c[2] end;
def nparts: sub("[-+].*$"; "") | split(".") | map(select(. != "*" and . != "x" and . != "X")) | length;
# comparator satisfied by version $v ([maj, min, patch]); error when unparsable.
def cmp($v):
  gsub("^\\s+|\\s+$"; "") as $s
  | if $s == "*" or $s == "" then true else
    ($s | capture("^(?<op>>=|<=|>|<|=|\\^|~)?\\s*(?<ver>[0-9][0-9A-Za-z.*+-]*)$")) as $c
    | ($c.ver | sv) as $a
    | ($c.ver | nparts) as $n
    | ($c.op // "^") as $op
    | (if $n == 1 then [$a[0] + 1, 0, 0] else [$a[0], $a[1] + 1, 0] end) as $tilde
    | (if $a[0] > 0 then [$a[0] + 1, 0, 0]
       elif $n == 1 then [1, 0, 0]
       elif $a[1] > 0 or $n == 2 then [0, $a[1] + 1, 0]
       else [0, 0, $a[2] + 1] end) as $caret
    | if $op == "^" then $v >= $a and $v < $caret
      elif $op == "~" then $v >= $a and $v < $tilde
      elif $op == "=" then (if $n == 3 then $v == $a else $v >= $a and $v < $tilde end)
      elif $op == ">=" then $v >= $a
      elif $op == ">" then (if $n == 3 then $v > $a else $v >= $tilde end)
      elif $op == "<" then $v < $a
      else (if $n == 3 then $v <= $a else $v < $tilde end) end
    end;
def satisfies($req; $v): try ([$req | split(",")[] | cmp($v)] | all) catch null;

$idx[0] as $i
| $deps[]
| if .skip != null then .
  else
    . as $d
    | ([($i[$d.package | ascii_downcase] // [])[] | select(.yanked != true and (.vers | type) == "string" and (.vers | contains("-") | not)) | .vers]) as $c
    | if ($c | length) == 0 then error("lts: no eligible version in the crates.io index for " + $d.package) else
      ($c | max_by(sv)) as $lat
      | ($d.current | sv) as $cur
      | if ($lat | sv) > $cur
        then {ecosystem: "cargo", dir: $d.dir, path: $d.path, package: $d.package, current: $d.current, latest: $lat,
              major: newmajor($cur; $lat | sv), blocked: (satisfies($d.req; $lat | sv) == false)}
        else empty end
    end
  end
