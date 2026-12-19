#!/usr/bin/env bash
# cut-release — publish the root tag, then the mcp tag without its local replace.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

release_file="internal/project/wire/stream.go"
root_module="github.com/zachbornheimer/evident-output/v2"
release_paths=(
	"$release_file"
	README.md
	mcp/docs/mcp.md
	mcp/internal/agent/sections/embedded
	mcp/skills
	mcp/integrations
	mcp/go.mod
	mcp/internal/buildversion/buildversion.go
	CHANGELOG.md
	testdata/api_golden_released.txt
)

die() { echo "cut-release: $*" >&2; exit 1; }

git rev-parse --is-inside-work-tree >/dev/null 2>&1 || die "not a git repository"

branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "$branch" != "main" && "${CUT_RELEASE_ALLOW_BRANCH:-}" != "1" ]]; then
	die "must run on main (got ${branch}); set CUT_RELEASE_ALLOW_BRANCH=1 to override"
fi

if [[ -n "$(git status --porcelain)" && "${CUT_RELEASE_ALLOW_DIRTY:-}" != "1" ]]; then
	git status --short >&2
	die "working tree dirty. Commit implementation first, or set CUT_RELEASE_ALLOW_DIRTY=1"
fi

published="$(sed -n 's/^const Release = "\(v[^"]*\)"/\1/p' "$release_file" | head -1)"
[[ -n "$published" ]] || die "could not parse Release from $release_file"

if [[ -n "${VERSION:-}" ]]; then
	release_tag="$VERSION"
elif [[ "$published" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
	release_tag="v${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((BASH_REMATCH[3] + 1))"
else
	die "current ${published} is not vMAJOR.MINOR.PATCH; pass VERSION=..."
fi
[[ "$release_tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "VERSION must be vMAJOR.MINOR.PATCH (got ${release_tag})"

refuse_existing_tag() {
	if git rev-parse -q --verify "refs/tags/$1" >/dev/null 2>&1; then
		die "tag $1 already exists — refuse to move it"
	fi
}
refuse_existing_tag "mcp/${release_tag}"
refuse_existing_tag "$release_tag"
echo "cut-release: ${published} → ${release_tag}"

promote_changelog() {
	local bare="${release_tag#v}"
	local release_date="${CUT_RELEASE_DATE:-$(date +%Y-%m-%d)}"
	local old tmp
	if [[ ! -f CHANGELOG.md || "${CUT_RELEASE_ALLOW_CHANGELOG_DRIFT:-}" == "1" ]]; then
		return 0
	fi
	if grep -Eq "^## \[${bare}\]( |$)" CHANGELOG.md; then
		return 0
	fi
	if grep -Fxq "## [Unreleased]" CHANGELOG.md; then
		old="## [Unreleased]"
	elif grep -Fxq "## ${bare} (unreleased)" CHANGELOG.md; then
		old="## ${bare} (unreleased)"
	else
		die "CHANGELOG.md has neither '## [Unreleased]', '## ${bare} (unreleased)', nor '## [${bare}]'. Set CUT_RELEASE_ALLOW_CHANGELOG_DRIFT=1 only if intentional."
	fi
	tmp="$(mktemp)"
	awk -v old="$old" -v new="## [${bare}] - ${release_date}" '$0 == old {print new; next} {print}' CHANGELOG.md >"$tmp"
	mv "$tmp" CHANGELOG.md
	echo "cut-release: CHANGELOG.md: ${old} → ## [${bare}] - ${release_date}"
}
promote_changelog

tmp="$(mktemp)"
sed "s/^const Release = \"v[^\"]*\"/const Release = \"${release_tag}\"/" "$release_file" >"$tmp"
mv "$tmp" "$release_file"

go run ./tools/scripts/sync-release-pins
cp testdata/api_golden.txt testdata/api_golden_released.txt
(cd mcp && go generate ./internal/agent/sections)
go test . -run 'PublishedRelease|VersionDrift' -count=1

git add -- "${release_paths[@]}" 2>/dev/null || true
if [[ -n "$(git status --porcelain -- "${release_paths[@]}")" ]]; then
	git commit -m "${CUT_RELEASE_MESSAGE:-chore(${release_tag}): cut release}"
else
	echo "cut-release: no pin-file changes to commit (Release already ${release_tag}?)"
fi

publish_annotated_tag() {
	local tag="$1"
	git tag -a "$tag" -m "$tag"
	echo "cut-release: tagged ${tag} at $(git rev-parse --short HEAD)"
	if [[ "${CUT_RELEASE_PUSH:-1}" == "1" ]]; then
		git push origin HEAD
		git push origin "refs/tags/${tag}"
		echo "cut-release: pushed HEAD and ${tag}"
	fi
}
publish_annotated_tag "$release_tag"

if ! (cd mcp && go mod edit -dropreplace="$root_module" && go mod tidy); then
	die "could not resolve ${root_module}@${release_tag} for mcp/go.mod. ${release_tag} is tagged (pushed: ${CUT_RELEASE_PUSH:-1}). Once the Go proxy serves it, run in mcp/: go mod edit -dropreplace=${root_module} && go mod tidy, then commit mcp/go.mod and mcp/go.sum and tag mcp/${release_tag}."
fi
if grep -Eq '^replace[[:space:]]|=>' mcp/go.mod; then
	die "mcp/go.mod still holds a replace directive; refusing to tag mcp/${release_tag}"
fi
git add mcp/go.mod mcp/go.sum
git commit -m "chore(mcp/${release_tag}): resolve the published root module"
publish_annotated_tag "mcp/${release_tag}"

if [[ "${CUT_RELEASE_PUSH:-1}" != "1" ]]; then
	echo "cut-release: skip push (CUT_RELEASE_PUSH=0)"
fi
echo "cut-release: done ${release_tag}"
