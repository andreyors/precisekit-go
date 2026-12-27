#!/usr/bin/env bash
# run.sh base-rev head-rev [benchcmp flags] builds the test binaries of both
# revisions with head's test files, runs their benchmarks in turns and compares
# the medians with benchcmp. The same revision twice is an A/A run that shows the
# noise. It works on exported copies and never touches the working tree.
#
# BENCH_PACKAGES limits the run to some packages ("./text ./csv"), BENCH_PAIRS
# sets the number of pairs (10). The report also goes to GITHUB_STEP_SUMMARY.
set -euo pipefail
cd "$(dirname "$0")/../../.."

if (($# < 2)); then
	echo "usage: $0 base-rev head-rev [benchcmp flags]" >&2
	exit 2
fi
base=$(git rev-parse --verify "$1^{commit}")
head=$(git rev-parse --verify "$2^{commit}")
shift 2
pairs=${BENCH_PAIRS:-10}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/benchcmp" ./internal/tools/benchcmp
for side in base head; do
	mkdir -p "$tmp/$side" "$tmp/bin/$side"
	git archive "${!side}" | tar -x -C "$tmp/$side"
done
: >"$tmp/notes"
: >"$tmp/base.txt"
: >"$tmp/head.txt"

if [[ -n ${BENCH_PACKAGES-} ]]; then
	read -r -a packages <<<"$BENCH_PACKAGES"
	packages=("${packages[@]#./}")
else
	packages=()
	while IFS= read -r package; do
		packages+=("$package")
	# The tool has no benchmarks, only test input that looks like one.
	done < <(cd "$tmp/head" && grep -rl --include='*_test.go' --exclude-dir=benchcmp '^func Benchmark' . | sed 's|^\./||; s|/[^/]*$||; s|.*_test\.go$|.|' | sort -u)
fi

# Base gets head's tests, their data and the packages that only tests use.
find "$tmp/base" -name '*_test.go' -delete
(cd "$tmp/head" && find . -type f \( -name '*_test.go' -o -path '*/testdata/*' -o -path './internal/*test/*' \)) |
	while IFS= read -r file; do
		dir=${file%/*}
		# A package that base does not have stays absent.
		if [[ $file == ./internal/*test/* || -d $tmp/base/${dir%%/testdata*} ]]; then
			mkdir -p "$tmp/base/$dir"
			cp "$tmp/head/$file" "$tmp/base/$file"
		fi
	done

# build side package: compiles the test binary. On base, declarations that do not
# compile are removed one round after another until the rest builds.
build() {
	local side=$1 package=$2 removed
	while ! (cd "$tmp/$side" && go test -c -gcflags=-e -o "$tmp/bin/$side/${package//\//_}" "./$package") >"$tmp/build.log" 2>&1; do
		if [[ $side == head ]]; then
			cat "$tmp/build.log" >&2
			return 1
		fi
		if ! removed=$("$tmp/benchcmp" prune "$tmp/base/$package" "$tmp/build.log" 2>/dev/null); then
			printf -- '- **%s skipped**, it does not build on base: `%s`\n' "$package" \
				"$(grep -v '^#' "$tmp/build.log" | head -n 1 | tr '`' "'")" >>"$tmp/notes"
			rm -f "$tmp/bin/base/${package//\//_}"
			return 0
		fi
		# Blanking an unused import removes no declaration.
		if [[ -n $removed ]]; then
			echo "- $package: left out of the base build: ${removed//$'\n'/ }" >>"$tmp/notes"
		fi
	done
}

for package in "${packages[@]}"; do
	build head "$package"
	if [[ -d $tmp/base/$package ]]; then
		build base "$package"
	else
		echo "- **$package skipped**, base does not have it" >>"$tmp/notes"
	fi
done

# bench side package: appends one run of every benchmark to the side's output.
bench() {
	local side=$1 package=$2
	local binary=$tmp/bin/$side/${package//\//_}
	[[ -x $binary ]] || return 0
	if ! (cd "$tmp/$side/$package" && "$binary" -test.run='^$' -test.bench=. -test.benchmem \
		-test.cpu=4 -test.benchtime=20ms) >"$tmp/run.log" 2>&1; then
		if [[ $side == head ]]; then
			echo "the benchmarks of $package fail on head:" >&2
			cat "$tmp/run.log" >&2
			exit 1
		fi
		local note="- **$package fails on base**, its failed benchmarks are not compared"
		grep -qxF -e "$note" "$tmp/notes" || echo "$note" >>"$tmp/notes"
	fi
	cat "$tmp/run.log" >>"$tmp/$side.txt"
}

for ((pair = 1; pair <= pairs; pair++)); do
	start=$SECONDS
	for package in "${packages[@]}"; do
		# The order flips every pair, so that drift does not favour one side.
		if ((pair % 2)); then
			bench base "$package"
			bench head "$package"
		else
			bench head "$package"
			bench base "$package"
		fi
	done
	echo "pair $pair/$pairs: $((SECONDS - start))s" >&2
done

status=0
"$tmp/benchcmp" "$@" "$tmp/base.txt" "$tmp/head.txt" >"$tmp/report.md" || status=$?
{
	echo "base \`${base:0:12}\`, head \`${head:0:12}\`, $pairs pairs, ${SECONDS}s"
	echo
	if [[ -s $tmp/notes ]]; then
		cat "$tmp/notes"
		echo
	fi
	cat "$tmp/report.md"
} | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
exit "$status"
