#!/bin/sh
set -euC
TITLE=${1:-${POST_TITLE:-}}
case "$TITLE" in ''|*'
'*) echo 'Use: task new-post TITLE="My post title" (one line)' >&2; exit 1;; esac
SLUG=$(printf '%s' "$TITLE" | LC_ALL=C tr 'A-Z' 'a-z' | LC_ALL=C sed 's/[^a-z0-9]/-/g;s/--*/-/g;s/^-//;s/-$//')
[ -n "$SLUG" ] || { echo 'Title needs a letter or digit for the filename' >&2; exit 1; }
YEAR=$(date +%Y)
DIR="content/posts/$YEAR"
mkdir -p "$DIR"
FILE="$DIR/$SLUG.md"
for existing in content/posts/*/"$SLUG.md"; do
 [ ! -e "$existing" ] || { echo "Post already exists: $existing" >&2; exit 1; }
done
YAML_TITLE=$(printf '%s' "$TITLE" | sed "s/'/''/g")

cat > "$FILE" <<EOF
---
title: '$YAML_TITLE'
date: $(date +%Y-%m-%d)
published: false
description:
---

EOF

echo "Created $FILE"
