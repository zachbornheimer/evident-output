#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "$0")" && pwd)"
cut_script="$script_dir/cut-release.sh"
root_module="github.com/zachbornheimer/evident-output/v2"
mcp_module="github.com/zachbornheimer/evident-output/mcp/v2"
release_tag="v2.0.0"
mcp_release_tag="mcp/${release_tag}"
release_date="2026-01-01"
release_heading="## [2.0.0] - ${release_date}"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

fail() {
	echo "cut-release.test.sh: FAIL: $*" >&2
	exit 1
}

assert_contains() {
	local haystack="$1" needle="$2" context="$3"
	if [[ "$haystack" != *"$needle"* ]]; then
		fail "$context: missing '$needle' in: $haystack"
	fi
}

assert_absent() {
	local haystack="$1" needle="$2" context="$3"
	if [[ "$haystack" == *"$needle"* ]]; then
		fail "$context: unexpected '$needle' in: $haystack"
	fi
}

tag_exists() {
	git -C "$1" rev-parse -q --verify "refs/tags/$2" >/dev/null
}

show_at() {
	git -C "$1" show "$2:$3"
}

write_module_proxy() {
	local proxy="$work/proxy"
	local version_dir="$proxy/$root_module/@v"
	local go_mod zip_root
	go_mod="module $root_module

go 1.25.0"
	zip_root="$work/ziproot/$root_module@$release_tag"
	mkdir -p "$version_dir" "$zip_root"
	printf '%s\n' "$release_tag" >"$version_dir/list"
	printf '{"Version":"%s","Time":"2026-01-01T00:00:00Z"}\n' "$release_tag" >"$version_dir/$release_tag.info"
	printf '%s\n' "$go_mod" >"$version_dir/$release_tag.mod"
	printf '%s\n' "$go_mod" >"$zip_root/go.mod"
	printf 'package evo\n' >"$zip_root/evo.go"
	(cd "$work/ziproot" && command zip -qr "$version_dir/$release_tag.zip" "$root_module@$release_tag")
	printf '%s\n' "$proxy"
}

scratch_repo() {
	local changelog="$1" dir
	dir="$(mktemp -d "$work/repo.XXXXXX")"
	mkdir -p \
		"$dir/tools/scripts/sync-release-pins" \
		"$dir/internal/project/wire" \
		"$dir/testdata" \
		"$dir/mcp/internal/agent/sections/embedded" \
		"$dir/mcp/skills" \
		"$dir/mcp/integrations" \
		"$dir/mcp/internal/buildversion" \
		"$dir/mcp/docs"
	cp "$cut_script" "$dir/tools/scripts/cut-release.sh"
	printf 'module %s\n\ngo 1.25.0\n' "$root_module" >"$dir/go.mod"
	printf 'package evo\n' >"$dir/evo.go"
	printf 'package wire\n\nconst Release = "v1.0.0"\n' >"$dir/internal/project/wire/stream.go"
	printf 'package main\n\nfunc main() {}\n' >"$dir/tools/scripts/sync-release-pins/main.go"
	printf 'api\n' >"$dir/testdata/api_golden.txt"
	printf '%s' "$changelog" >"$dir/CHANGELOG.md"
	printf 'package sections\n' >"$dir/mcp/internal/agent/sections/sections.go"
	printf 'module %s\n\ngo 1.25.0\n\nrequire %s %s\n\nreplace %s => ..\n' \
		"$mcp_module" "$root_module" "$release_tag" "$root_module" >"$dir/mcp/go.mod"
	printf '# scratch\n' >"$dir/README.md"
	printf '# mcp\n' >"$dir/mcp/docs/mcp.md"
	printf '# mcp\n' >"$dir/mcp/internal/agent/sections/embedded/mcp.md"
	printf '# skill\n' >"$dir/mcp/skills/skill.md"
	printf '# integration\n' >"$dir/mcp/integrations/integration.md"
	printf 'package buildversion\n' >"$dir/mcp/internal/buildversion/buildversion.go"
	printf 'package main\n\nimport _ "%s"\n\nfunc main() {}\n' "$root_module" >"$dir/mcp/main.go"
	git -C "$dir" init --quiet -b main
	git -C "$dir" add .
	git -C "$dir" commit --quiet -m "chore: scratch"
	printf '%s\n' "$dir"
}

invoke_cut() {
	local dir="$1"
	shift
	local -a env_args=(
		"VERSION=$release_tag"
		"CUT_RELEASE_PUSH=0"
		"CUT_RELEASE_DATE=$release_date"
		"GOPROXY=file://${proxy}"
		"GOSUMDB=off"
		"GOFLAGS=-modcacherw"
		"GOMODCACHE=$dir/.gomodcache"
		"GOTOOLCHAIN=local"
		"GOWORK=off"
	)
	if [[ $# -gt 0 ]]; then
		env_args+=("$@")
	fi
	cut_status=0
	cut_output="$(cd "$dir" && env "${env_args[@]}" bash tools/scripts/cut-release.sh 2>&1)" || cut_status=$?
}

require_status() {
	local label="$1" want="$2"
	if [[ "$want" -eq 0 ]]; then
		[[ "$cut_status" -eq 0 ]] || fail "$label: exited $cut_status: $cut_output"
		return
	fi
	[[ "$cut_status" -ne 0 ]] || fail "$label: expected refusal: $cut_output"
}

assert_tag_absent() {
	local dir="$1" tag="$2" label="$3"
	if tag_exists "$dir" "$tag"; then
		fail "$label: tag $tag must not exist"
	fi
}

assert_root_release() {
	local dir="$1" label="$2" released stream root_go_mod
	released="$(show_at "$dir" "$release_tag" CHANGELOG.md)"
	assert_contains "$released" "$release_heading" "$label"
	assert_absent "$released" "## [Unreleased]" "$label"
	assert_absent "$released" "## 2.0.0 (unreleased)" "$label"
	stream="$(show_at "$dir" "$release_tag" internal/project/wire/stream.go)"
	assert_contains "$stream" "const Release = \"$release_tag\"" "$label"
	root_go_mod="$(show_at "$dir" "$release_tag" mcp/go.mod)"
	assert_contains "$root_go_mod" "replace $root_module => .." "$label"
}

assert_mcp_follows_root() {
	local dir="$1" label="$2" root_commit mcp_parent mcp_go_mod
	root_commit="$(git -C "$dir" rev-parse "$release_tag^{commit}")"
	mcp_parent="$(git -C "$dir" rev-parse "$mcp_release_tag^")"
	[[ "$root_commit" == "$mcp_parent" ]] || fail "$label: $mcp_release_tag must follow $release_tag"
	mcp_go_mod="$(show_at "$dir" "$mcp_release_tag" mcp/go.mod)"
	assert_absent "$mcp_go_mod" "replace" "$label"
	assert_absent "$mcp_go_mod" "=>" "$label"
	assert_contains "$mcp_go_mod" "$root_module $release_tag" "$label"
}

expect_released() {
	local label="$1" changelog="$2" dir
	dir="$(scratch_repo "$changelog")"
	invoke_cut "$dir"
	require_status "$label" 0
	assert_contains "$cut_output" "cut-release: v1.0.0 → $release_tag" "$label"
	assert_contains "$cut_output" "cut-release: CHANGELOG.md:" "$label"
	assert_contains "$cut_output" "cut-release: done $release_tag" "$label"
	assert_root_release "$dir" "$label"
	assert_mcp_follows_root "$dir" "$label"
}

expect_refused() {
	local label="$1" changelog="$2" needle="$3" prep="${4:-}" dir
	dir="$(scratch_repo "$changelog")"
	if [[ -n "$prep" ]]; then
		"$prep" "$dir"
	fi
	if [[ $# -gt 4 ]]; then
		shift 4
		invoke_cut "$dir" "$@"
	else
		invoke_cut "$dir"
	fi
	require_status "$label" 1
	assert_contains "$cut_output" "$needle" "$label"
	assert_tag_absent "$dir" "$release_tag" "$label"
}

expect_drift_override() {
	local dir changelog_after
	dir="$(scratch_repo "$stale")"
	invoke_cut "$dir" CUT_RELEASE_ALLOW_CHANGELOG_DRIFT=1
	require_status "drift override" 0
	changelog_after="$(show_at "$dir" "$release_tag" CHANGELOG.md)"
	assert_contains "$changelog_after" "## [1.9.0] - 2025-01-01" "drift override"
	assert_absent "$changelog_after" "## [2.0.0]" "drift override"
	tag_exists "$dir" "$release_tag" || fail "drift override: tag $release_tag missing"
}

expect_existing_tag_unmoved() {
	local dir existing_target after_target
	dir="$(scratch_repo "$unreleased")"
	plant_existing_tag "$dir"
	existing_target="$(git -C "$dir" rev-parse "$release_tag^{commit}")"
	invoke_cut "$dir"
	require_status "existing tag" 1
	assert_contains "$cut_output" "tag $release_tag already exists" "existing tag"
	after_target="$(git -C "$dir" rev-parse "$release_tag^{commit}")"
	[[ "$existing_target" == "$after_target" ]] || fail "existing tag: tag moved"
}

checkout_feature() {
	git -C "$1" checkout --quiet -b feature
}

dirty_evo() {
	printf 'uncommitted\n' >"$1/evo.go"
}

plant_existing_tag() {
	git -C "$1" tag -a "$release_tag" -m existing
}

proxy="$(write_module_proxy)"
unreleased=$'# Changelog\n\n## [Unreleased]\n\n- first\n'
legacy=$'# Changelog\n\n## 2.0.0 (unreleased)\n\n- first\n'
stale=$'# Changelog\n\n## [1.9.0] - 2025-01-01\n\n- old\n'

expect_released "[Unreleased]" "$unreleased"
expect_released "X.Y.Z (unreleased)" "$legacy"
expect_refused drift "$stale" "cut-release: CHANGELOG.md has neither"
assert_contains "$cut_output" "## [2.0.0]" "drift"
expect_drift_override
expect_existing_tag_unmoved
expect_refused "branch guard" "$unreleased" "must run on main" checkout_feature
expect_refused "dirty guard" "$unreleased" "working tree dirty" dirty_evo
expect_refused "version guard" "$unreleased" "VERSION must be vMAJOR.MINOR.PATCH" "" VERSION=2.0.0

echo "cut-release.test.sh: ok"
