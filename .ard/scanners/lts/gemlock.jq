# gemlock.jq: Gemfile.lock text in, normalized gem records out.
#
# Run:  jq -c -n --arg dir DIR --arg path DIR/Gemfile.lock --rawfile text Gemfile.lock \
#         -f gemlock.jq
# The lockfile is parsed as text; the Gemfile (Ruby code) is never read or run.
# Direct gems are the names in DEPENDENCIES; the current version is the
# `    name (x.y.z)` line under specs: of a GEM section, platform suffix removed.
# Gems from a GIT or PATH section, or marked `name!`, become {skip: "..."}.
# A GEM remote other than rubygems.org, or a direct gem without a spec line,
# is an error (the scan fails closed). Output per direct gem, in DEPENDENCIES
# order: {ecosystem: "gem", dir, path, package, current, constraint}. The
# constraint is the text inside the parentheses, or "". Pure; valid on jq 1.6.

def sections:
  reduce ($text | gsub("\r"; "") | split("\n")[]) as $l ([];
    if ($l | test("^[^ ]")) then . + [{name: $l, lines: []}]
    elif length == 0 or ($l | test("^ *$")) then .
    else (.[-1].lines += [$l]) end);

sections as $secs
| [ $secs[] | select(.name == "GEM") | .lines[] | capture("^  remote: (?<r>.*)$").r ] as $remotes
| ( $remotes[] | select((. | rtrimstr("/")) != "https://rubygems.org")
    | error("lts: " + $path + " uses private gem source " + .) ),
  ( [ $secs[] | select(.name == "GIT" or .name == "PATH") | .lines[]
      | capture("^    (?<n>[^ ]+) \\(").n ] ) as $nonreg
  | ( [ $secs[] | select(.name == "GEM") | .lines[]
        | capture("^    (?<n>[^ ]+) \\((?<v>[^)]*)\\)$") | {key: .n, value: (.v | sub("-.*$"; ""))} ]
      | reverse | from_entries ) as $specs
  | $secs[] | select(.name == "DEPENDENCIES") | .lines[]
  | (. as $line | [capture("^  (?<n>[^ ]+)(?: \\((?<c>.*)\\))?$")] | first // error("lts: " + $path + ": cannot parse dependency line " + ($line | .[0:100])))
  | (.n | endswith("!")) as $bang
  | (.n | rtrimstr("!")) as $name
  | if $bang or ($nonreg | index($name)) != null
    then {skip: ($path + ": " + $name + " comes from a git/path source")}
    elif $specs[$name] == null then error("lts: " + $path + ": no spec for direct gem " + $name)
    else {ecosystem: "gem", dir: $dir, path: $path, package: $name, current: $specs[$name], constraint: (.c // "")} end
