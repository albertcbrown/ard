# pylock.jq: a lockfile in, {normalised name: locked version} out.
#
# Run:  jq -c -n --arg kind toml|pipfile --slurpfile in lock.json -f pylock.jq
# kind toml: poetry.lock, uv.lock or pdm.lock converted to JSON (every
# [[package]] with name and version; uv's virtual or editable workspace entries
# are skipped). kind pipfile: Pipfile.lock ("default" and "develop", version
# "==x.y.z"). The map is only used to look up names a manifest declares, so
# transitive packages never produce findings. Errors on any other shape. When
# a name is locked twice the last entry wins. Pure; valid on jq 1.6.

def norm: ascii_downcase | gsub("[-_.]+"; "-");
$in[0] as $l
| if $kind == "toml" then
    if ($l | type) != "object" then error("lts: unexpected lockfile shape") else
    [ ($l.package // [])[]
      | select((.name | type) == "string" and (.version | type) == "string")
      | select(((.source | type) == "object" and (.source.virtual != null or .source.editable != null)) | not)
      | {key: (.name | norm), value: .version} ] | from_entries end
  elif $kind == "pipfile" then
    if ($l | type) != "object" then error("lts: unexpected Pipfile.lock shape") else
    [ ($l.default // {}), ($l.develop // {}) | to_entries[]
      | select((.value | type) == "object" and (.value.version | type) == "string")
      | {key: (.key | norm), value: (.value.version | sub("^==="; "") | sub("^=="; ""))} ] | from_entries end
  else error("lts: unknown lock kind") end
