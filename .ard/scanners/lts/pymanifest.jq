# pymanifest.jq: one Python manifest record in, direct-dependency records out.
#
# Run:  jq -c -n --slurpfile in record.json -f pymanifest.jq
# $in[0] is {kind, dir, path, text} for kind "requirements" (requirements*.txt
# as text) or {kind, dir, path, json} for "pyproject" (pyproject.toml as JSON:
# PEP 621 dependencies, optional-dependencies and dependency-groups, Poetry,
# PDM and uv dev dependencies) and "pipfile" (Pipfile as JSON). Nothing is
# executed; setup.py and build backends are never read or run.
# Output per direct dependency: {ecosystem: "pypi", dir, path, package, constraint}
# with the package name normalised per PEP 503 and constraint a comma-separated
# specifier list ("" for none), or {skip: "..."} for requirements that cannot be
# compared (URL, VCS and path requirements). A requirement
# without a version is kept with constraint "" so a lockfile can supply one. An index other than
# https://pypi.org/simple is an error (the scan fails closed). Pure; valid on
# jq 1.6.

$in[0] as $r
| $r.path as $path
| def norm: ascii_downcase | gsub("[-_.]+"; "-");
  def pub($u): ($u | type) != "string" or (($u | rtrimstr("/")) == "https://pypi.org/simple");
  def chkidx($u): if pub($u) then empty else error("lts: " + $path + " uses a private package index " + ($u | tostring | .[0:100])) end;
  def rec($name; $c): {ecosystem: "pypi", dir: $r.dir, path: $path, package: ($name | norm), constraint: $c};
  def skip($why): {skip: ($path + ": " + $why)};
  # PEP 508 requirement string.
  def req:
    (sub("\\s*;.*$"; "") | sub("^\\s+"; "") | sub("\\s+$"; "")) as $x
    | ([$x | capture("^(?<n>[A-Za-z0-9](?:[A-Za-z0-9._-]*[A-Za-z0-9])?)\\s*(?:\\[[^\\]]*\\])?\\s*(?<c>.*)$")] | first) as $m
    | if $m == null then error("lts: " + $path + ": cannot parse requirement " + ($x | .[0:100]))
      else ($m.c | gsub("[() \t]"; "")) as $c
        | if ($c | startswith("@")) then skip($m.n + " is a URL requirement")
          elif $c == "" then rec($m.n; "")
          elif ($c | test("^(===?|~=|!=|<=?|>=?)[0-9][0-9A-Za-z.*+!_-]*(,(===?|~=|!=|<=?|>=?)[0-9][0-9A-Za-z.*+!_-]*)*$")) then rec($m.n; $c)
          else error("lts: " + $path + ": cannot parse requirement " + ($x | .[0:100])) end
      end;
  # Poetry / Pipfile constraint: bare versions are exact pins.
  def poetryc:
    gsub("(?<op>[<>=!~^]+)\\s+"; "\(.op)") | gsub("^\\s+|\\s+$"; "") | gsub("\\s*,\\s*"; ",") | gsub("\\s+"; ",")
    | if . == "*" then ""
      else split(",") | map(if test("^[0-9]") then "==" + . else . end) | join(",") end;
  def table($t; $named):
    ($t // {}) | if type == "object" then to_entries[] else empty end
    | .key as $k | .value as $v
    | if ($k | ascii_downcase) == "python" then empty
      elif ($v | type) == "string" then rec($k; $v | poetryc)
      elif ($v | type) == "object" then
        if ($v | has("git") or has("path") or has("url") or has("file") or has("editable")) then skip($k + " comes from a git/path/url source")
        elif ($v.version | type) == "string" then rec($k; $v.version | poetryc)
        else skip($k + " has no version constraint") end
      else skip($k + " has an unsupported constraint") end;
  def strs: if type == "array" then .[] | select(type == "string") else empty end;
  def groups: if type == "object" then .[] | strs else empty end;

  if $r.kind == "requirements" then
    ($r.text | gsub("\r"; "") | gsub("\\\\\n"; " ") | split("\n")[]
      | sub("(^|\\s)#.*$"; "") | gsub("\\s--hash=\\S+"; "") | sub("^\\s+"; "") | sub("\\s+$"; "")) as $l
    | if $l == "" then empty
      elif ($l | test("^(-i|--index-url|--extra-index-url)(\\s|=|$)")) then
        ($l | sub("^(-i|--index-url|--extra-index-url)(\\s+|=)?"; "")) as $u | chkidx($u)
      elif ($l | test("^(-r|-c|--requirement|--constraint)(\\s|=|$)")) then skip("option \"" + ($l | .[0:60]) + "\" is not followed")
      elif ($l | test("^(-e|--editable)(\\s|=|$)")) then skip("editable requirement \"" + ($l | .[0:60]) + "\"")
      elif ($l | test("^-")) then empty
      elif ($l | test("://|^[./~]|\\s@\\s")) then skip("URL or path requirement \"" + ($l | .[0:60]) + "\"")
      else $l | req end
  elif $r.kind == "pyproject" then
    ($r.json) as $j
    | ( ( ($j.tool.poetry.source // [])[]?.url, ($j.tool.pdm.source // [])[]?.url, ($j.tool.uv.index // [])[]?.url,
          $j.tool.uv["index-url"], ($j.tool.uv["extra-index-url"] // [])[]? ) as $u
        | chkidx($u) )
  else empty end,
  if $r.kind == "pyproject" then
    $r.json as $j
    | ([ ($j.tool.uv.sources // {}) | to_entries[] | select(.value | type == "object" and (has("git") or has("path") or has("url") or has("workspace"))) | .key | norm ]) as $nonreg
    | ( ( ( ($j.project.dependencies | strs),
            ($j.project["optional-dependencies"] | groups),
            ($j["dependency-groups"] | groups),
            ($j.tool.uv["dev-dependencies"] | strs),
            ($j.tool.pdm["dev-dependencies"] | groups) ) | req )
        | . as $o
        | if $o.package != null and ($nonreg | index($o.package)) != null then skip($o.package + " comes from a git/path source") else $o end ),
      table($j.tool.poetry.dependencies; true),
      table($j.tool.poetry["dev-dependencies"]; true),
      ( ($j.tool.poetry.group // {}) | if type == "object" then .[] | table(.dependencies; true) else empty end )
  elif $r.kind == "pipfile" then
    ( ( ($r.json.source // [])[]?.url ) as $u | chkidx($u) ),
      table($r.json.packages; true), table($r.json["dev-packages"]; true)
  else empty end
