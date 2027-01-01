#!/bin/sh
set -eu

go_command=$1
profile=$2
minimum=$3
directory=$(dirname "$profile")
handwritten="$directory/handwritten.out"
summary="$directory/summary.txt"

# templ and sqlc output is regenerated from inputs and is not part of the threshold.
awk 'NR == 1 || ($1 !~ /\/internal\/database\/queries\// && $1 !~ /_templ\.go:/)' "$profile" > "$handwritten"

"$go_command" tool cover -func="$handwritten" > "$directory/functions.txt"
"$go_command" tool cover -html="$handwritten" -o "$directory/coverage.html"
cat "$directory/functions.txt"

# A combined -coverpkg profile may repeat each block across test binaries.
# Count each unique block once and treat it as covered if any binary executed it.
gate_result=0
awk -v minimum="$minimum" '
    BEGIN {
        if (minimum !~ /^[0-9]+([.][0-9]+)?$/ || minimum + 0 > 100) {
            print "Coverage threshold must be a percentage between 0 and 100."
            invalid = 1
            exit 2
        }
    }
    NR > 1 {
        statements[$1] = $2
        if ($3 > 0) hit[$1] = 1
    }
    END {
        if (invalid) exit 2
        for (block in statements) {
            total += statements[block]
            if (hit[block]) covered += statements[block]
        }
        if (total == 0) {
            print "No handwritten Go statements found in coverage profile."
            exit 1
        }
        printf "Handwritten Go statement coverage: %.2f%% (%d/%d); required: %s%%.\n", 100 * covered / total, covered, total, minimum
        if (100 * covered < minimum * total) {
            print "Coverage threshold failed."
            exit 1
        }
        print "Coverage threshold passed."
    }
' "$handwritten" > "$summary" || gate_result=$?

cat "$summary"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    {
        printf '## Go statement coverage\n\n'
        cat "$summary"
        printf '\n'
    } >> "$GITHUB_STEP_SUMMARY"
fi

exit "$gate_result"
