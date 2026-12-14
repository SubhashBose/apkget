#!/usr/bin/env bash
# Decide the release tag for the current commit.
#
#   REQUESTED_VERSION set   -> use it (1.4.0 or v1.4.0), failing if the tag exists.
#   REQUESTED_VERSION empty -> take the highest vX.Y.Z tag and add 1 to Z.
#                              With no tags yet, start at v0.0.1.
#
# Prints "tag=<tag>" and "skip=<true|false>" lines (GITHUB_OUTPUT format).
# skip=true means HEAD already carries a version tag, so auto mode must not
# release the same commit twice.
set -euo pipefail

semver='^v?([0-9]+)\.([0-9]+)\.([0-9]+)$'
requested="${REQUESTED_VERSION:-}"
requested="${requested//[[:space:]]/}"

if [[ -n "$requested" ]]; then
	if [[ ! "$requested" =~ $semver ]]; then
		echo "error: version '$requested' is not in X.Y.Z or vX.Y.Z form" >&2
		exit 1
	fi
	tag="v${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.${BASH_REMATCH[3]}"
	if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
		echo "error: tag $tag already exists" >&2
		exit 1
	fi
	echo "tag=$tag"
	echo "skip=false"
	exit 0
fi

existing="$(git tag --points-at HEAD --list 'v[0-9]*' | grep -E "$semver" | sort -V | tail -n 1 || true)"
if [[ -n "$existing" ]]; then
	echo "tag=$existing"
	echo "skip=true"
	exit 0
fi

latest="$(git tag --list 'v[0-9]*' | grep -E "$semver" | sort -V | tail -n 1 || true)"
if [[ -z "$latest" ]]; then
	latest="v0.0.0"
fi
[[ "$latest" =~ $semver ]]
echo "tag=v${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((BASH_REMATCH[3] + 1))"
echo "skip=false"
