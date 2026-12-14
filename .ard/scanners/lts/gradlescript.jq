# gradlescript.jq: a build.gradle / build.gradle.kts in, dependency records out.
#
# Run:  jq -c -n --arg dir . --arg path build.gradle.kts \
#         --rawfile text build.gradle.kts -f gradlescript.jq
# The script is never run: only literal coordinates in a dependency
# configuration ("g:a:1.2.3" or 'g:a:1.2.3') are read, by pattern. Anything
# dynamic (a variable, +, a range, libs.* accessor, project(), platform()) is a
# skip record, and a script with no coordinate at all gets a "not parsed" skip.
# Emits {ecosystem: "gradle", dir, path, package, current} and {skip: reason}.
# Pure; valid on jq 1.6.

def rec($name; $v):
  if ($v | type) != "string" or $v == "" then {skip: ($path + ": " + $name + " has no literal version")}
  elif ($v | test("[$+\\[\\](),*]|^latest\\.")) then {skip: ($path + ": " + $name + " version " + $v + " is dynamic")}
  else {ecosystem: "gradle", dir: $dir, path: $path, package: $name, current: $v} end;

def script:
  [ $text | split("\n")[] | select(test("^\\s*(//|\\*|/\\*)") | not) ] as $lines
  | [ $lines[]
      | (scan("\\b(?:implementation|api|compileOnly|runtimeOnly|testImplementation|testRuntimeOnly|testCompileOnly|kapt|ksp|annotationProcessor)\\s*\\(?\\s*(?:\"([^\"]*)\"|'([^']*)'|(libs\\.[A-Za-z0-9_.]+|project\\s*\\([^)]*\\)|(?:enforced)?[pP]latform\\s*\\([^)]*\\)|files\\s*\\([^)]*\\)|fileTree\\s*\\([^)]*\\)))")) ] as $hits
  | [ $hits[] | {lit: (.[0] // .[1]), other: .[2]} ] as $h
  | [ $h[]
      | if .other != null then {skip: ($path + ": " + .other + " is not a literal coordinate")}
        else (.lit | split(":")) as $x
          | if ($x | length) >= 3 then rec($x[0] + ":" + $x[1]; $x[2])
            else {skip: ($path + ": \"" + .lit + "\" is not a literal group:artifact:version coordinate")} end end ] as $r
  | $r[],
    (if ($r | map(select(.skip == null)) | length) == 0
     then {skip: ($path + ": Gradle script not parsed (not a version catalog or literal coordinates)")} else empty end);

script
