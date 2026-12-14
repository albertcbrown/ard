# composer.jq: `composer outdated --direct --locked --format=json` output in,
# normalized outdated records out.
#
# Run:  jq -c -n --arg dir DIR --arg path DIR/composer.json \
#         --slurpfile co composer-outdated.json -f composer.jq
# $co[0] is the object Composer prints ({"locked": [...]}). Platform requirements
# (php, hhvm, ext-*, lib-*, composer-*-api) and up-to-date packages are dropped.
# major is computed from the versions (the integer before the first dot, a leading
# v ignored), not taken from latest-status; it is false when either side is not
# numeric (dev branches). blocked is true when Composer reports update-possible
# (the constraint in composer.json excludes the latest release). A record without
# name, version or latest is an error, so the scan fails closed. Pure; valid on
# jq 1.6.

def platform: test("^(php|hhvm|php-64bit|php-ipv6|php-zts|php-debug|composer-plugin-api|composer-runtime-api|composer)$|^(ext|lib)-");
def maj: ltrimstr("v") | (capture("^(?<m>[0-9]+)(\\.|$)") // null) | if . == null then null else (.m | tonumber) end;
def nonempty: type == "string" and . != "";

[ ($co[0].locked // [])[]
  | if (type != "object") or ((.name | nonempty) | not) or ((.version | nonempty) | not) or ((.latest | nonempty) | not)
    then error("lts: composer record without name/version") else . end
  | select((.name | platform | not) and .["latest-status"] != "up-to-date" and .latest != .version)
  | (.version | maj) as $c
  | (.latest | maj) as $l
  | {ecosystem: "composer", dir: $dir, path: $path, package: .name, current: .version, latest: .latest,
     major: ($c != null and $l != null and $l > $c), blocked: (.["latest-status"] == "update-possible")}
][]
