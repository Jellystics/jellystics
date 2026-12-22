#!/usr/bin/env bash
# Tag the next stable version and push the tag, which starts the Release workflow.
set -euo pipefail

# The base is the highest stable tag: betas and release candidates are skipped.
PREVIOUS_VERSION=$(git tag --list 'v*' --sort=-version:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -n 1 || true)
PREVIOUS_VERSION=${PREVIOUS_VERSION:-v0.0.0}

IFS=. read -r MAJOR MINOR PATCH <<< "${PREVIOUS_VERSION#v}"

echo "Last stable version: $PREVIOUS_VERSION"
echo "Choose the version component to increment:"
echo "1. Major"
echo "2. Minor"
echo "3. Patch"

read -r -p "Enter your choice: " choice

case $choice in
    1)
        # Increment the major version
        NEW_VERSION="v$((MAJOR + 1)).0.0"
        ;;
    2)
        # Increment the minor version
        NEW_VERSION="v$MAJOR.$((MINOR + 1)).0"
        ;;
    3)
        # Increment the patch version
        NEW_VERSION="v$MAJOR.$MINOR.$((PATCH + 1))"
        ;;
    *)
        echo "Invalid choice. Exiting."
        exit 1
        ;;
esac

# Tag message
TAG_MESSAGE="Release version $NEW_VERSION"

# Create a new tag
git tag -a "$NEW_VERSION" -m "$TAG_MESSAGE"

# Push the tag to the remote repository
git push origin "$NEW_VERSION"

echo "Tag $NEW_VERSION has been created and pushed to the remote repository."
