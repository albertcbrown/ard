# pypi.jq: Python dependency records plus PyPI answers in, records for outdated.jq out.
#
# Run:  jq -c -n --slurpfile deps py.jsonl --slurpfile pypi pypi.json -f pypi.jq
# $deps holds pymanifest.jq records ({ecosystem, dir, path, package, constraint},
# or {skip}), each with an optional `locked` version from the directory's
# lockfile. $pypi is one object: normalised name -> the body of
# https://pypi.org/pypi/<name>/json (only .releases is read; .info.version is
# not trusted). Current version: the locked one, else an == / === pin, else the
# lower bound of the range (then `note` says so). Latest: the highest release
# that is not a pre-release, dev release or local version, has at least one
# file and not only yanked files. Errors on a missing or malformed answer or an
# unparsable current version (the scan fails closed). Emits {ecosystem, dir,
# path, package, current, latest, major, blocked, note?} only when latest is
# newer than current, one per directory and package. `blocked`: the declared
# constraint excludes latest (false when it cannot be evaluated). The version
# comparison covers epochs, release numbers, pre/dev/post; it is approximate
# for exotic versions. Pure; valid on jq 1.6.

def parse:
  ascii_downcase | sub("^v"; "") | sub("\\+.*$"; "")
  | [capture("^(?:(?<e>[0-9]+)!)?(?<r>[0-9]+(?:\\.[0-9]+)*)(?<rest>.*)$")] | first;
def post: "(?<s>^|[.\\-_0-9])(post|rev)[.\\-_]?[0-9]*";
def ispre($p): $p.rest | gsub(post; "\(.s)") | test("(a|b|c|rc|alpha|beta|pre|preview|dev)");
def rel($p): ($p.r | split(".") | map(tonumber));
def key($v):
  ($v | parse) as $p
  | if $p == null then error("lts: cannot parse version " + ($v | tostring | .[0:60]))
    else [($p.e // "0") | tonumber] + ((rel($p) + [range(0; 8) | 0])[0:8])
      + [if ispre($p) then -1 elif ($p.rest | test("post|rev|^[-.][0-9]")) then 1 else 0 end] end;
def relpad($v; $n): ((rel($v | parse)) + [range(0; $n) | 0])[0:$n];

def final($v): ($v | test("\\+") | not) and (($v | parse) as $p | $p != null and (ispre($p) | not));

def latest($body; $name):
  if ($body | type) != "object" or (($body.releases | type) != "object") then error("lts: no valid PyPI answer for " + $name)
  else [ $body.releases | to_entries[]
         | select(final(.key))
         | select((.value | type) == "array" and (.value | length) > 0 and ([.value[] | select(.yanked != true)] | length) > 0)
         | .key ]
       | if length == 0 then error("lts: no installable release on PyPI for " + $name)
         else max_by(key(.)) end end;

def clauses: split(",") | map(select(length > 0));
def pin: [clauses[] | capture("^===?(?<v>[0-9][^*]*)$").v] | first;
def lower: [clauses[] | capture("^(?:>=|~=|\\^|~|>)(?<v>[0-9][0-9A-Za-z.!+_-]*)$").v] | first;

# Does version $v satisfy one clause?
def sat($v; $c):
  ([$c | capture("^(?<op>===?|~=|!=|<=|>=|<|>|\\^|~)(?<ver>[0-9][0-9A-Za-z.!+_*-]*)$")] | first) as $m
  | if $m == null then true
    else $m.ver as $w
      | if ($w | test("\\*")) then
          ($w | sub("\\.?\\*$"; "") | parse) as $pw
          | if $pw == null then true else
              (rel($pw)) as $b | (rel($v | parse)) as $x
              | ($x[0:($b | length)] == $b) as $in
              | if $m.op == "==" or $m.op == "===" then $in elif $m.op == "!=" then ($in | not) else true end end
        elif (($w | parse) == null) then true
        else key($v) as $kv | key($w) as $kw
          | (rel($w | parse)) as $b | (rel($v | parse)) as $x
          | if $m.op == "==" or $m.op == "===" then $kv == $kw
            elif $m.op == "!=" then $kv != $kw
            elif $m.op == "<" then $kv < $kw
            elif $m.op == "<=" then $kv <= $kw
            elif $m.op == ">" then $kv > $kw
            elif $m.op == ">=" then $kv >= $kw
            elif $m.op == "~=" then
              ($kv >= $kw) and (if ($b | length) < 2 then true else $x[0:(($b | length) - 1)] == $b[0:(($b | length) - 1)] end)
            elif $m.op == "~" then
              ($kv >= $kw) and ((if ($b | length) < 2 then 1 else 2 end) as $k | $x[0:$k] == $b[0:$k])
            else # ^
              ($kv >= $kw)
              and ((([range(0; $b | length) | select($b[.] != 0)] | first) // (($b | length) - 1)) as $i
                   | $x[0:$i] == $b[0:$i] and $x[$i] == $b[$i])
            end
        end
    end;
def blocked($v; $cs): if ($cs | test("\\|\\|")) then false else ([$cs | clauses[] | sat($v; .)] | all | not) end;

def resolve:
  . as $d
  | (.constraint // "") as $c
  | if (.locked | type) == "string" then {d: $d, cur: .locked, note: null}
    elif ($c | pin) != null then {d: $d, cur: ($c | pin), note: null}
    elif ($c | lower) != null then
      {d: $d, cur: ($c | lower), note: ("There is no lockfile or `==` pin, so the current version is the lower bound of the declared range `" + ($c | .[0:100]) + "`.")}
    else {skip: ($d.path + ": " + $d.package + " has no locked version, pin or lower bound")} end;

$pypi[0] as $p
| ( $deps[] | select(.skip != null) ),
  ( [ $deps[] | select(.skip == null) ]
    | sort_by(.locked == null and (.constraint | pin) == null)
    | map(resolve) ) as $all
| ( $all[] | select(.skip != null) ),
  ( [ $all[] | select(.skip == null) ] | group_by([.d.dir, .d.package]) | map(first)[]
    | .d as $d | .cur as $cur
    | latest($p[$d.package]; $d.package) as $lat
    | select(key($lat) > key($cur))
    | {ecosystem: "pypi", dir: $d.dir, path: $d.path, package: $d.package, current: $cur, latest: $lat,
       major: (relpad($lat; 1)[0] > relpad($cur; 1)[0]),
       blocked: blocked($lat; ($d.constraint // "")),
       note: .note} )
