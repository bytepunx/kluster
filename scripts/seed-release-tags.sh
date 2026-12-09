#!/bin/sh
# Seed each code component's release tag at the last release-please release (v1.4.0),
# so that flai release --pending continues the v1 line instead of starting at
# 0.0.0. Creates annotated tags <component>/<base> on the commit <base> peels
# to, leaves one already there alone, refuses one on another commit, and
# pushes nothing.
#
# Usage: scripts/seed-release-tags.sh [base-tag]   (default v1.4.0)
set -eu

base=${1:-v1.4.0}

cd "$(git rev-parse --show-toplevel)"

if ! commit=$(git rev-parse --verify --quiet "refs/tags/$base^{commit}"); then
	echo "seed-release-tags: tag $base not found here; run git fetch --tags and try again" >&2
	exit 1
fi

created=""
for component in kluster kluster-lib; do
	tag="$component/$base"
	if existing=$(git rev-parse --verify --quiet "refs/tags/$tag^{commit}"); then
		if [ "$existing" = "$commit" ]; then
			echo "seed-release-tags: $tag already on $commit, left alone"
			continue
		fi
		echo "seed-release-tags: $tag is on $existing, not $commit ($base); not moving it" >&2
		exit 1
	fi
	git tag -a "$tag" "$commit" -m "$component $base: continues the $base release made by release-please"
	echo "seed-release-tags: created $tag on $commit"
	created="$created $tag"
done

if [ -n "$created" ]; then
	echo "seed-release-tags: publish with: git push origin$created"
fi
