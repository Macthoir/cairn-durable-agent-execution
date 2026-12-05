set +e
release_tag=$1
if [ -z "$release_tag" ]; then
    echo "Release tag not specified"
    exit 1
fi

if ! gh release download "$release_tag" \
    --repo Macthoir/cairn-durable-agent-execution \
    --pattern "cairn_${release_tag}_darwin_arm64" \
    --clobber \
    --output cairn; then
    echo "Failed to download release ${release_tag}" >&2
    exit 1
fi

if ! chmod +x cairn; then
    echo "Failed to make cairn executable"
    exit 1
fi

if ! actual_version=$(./cairn version); then
    echo "Failed to run cairn version" >&2
    exit 1
fi

if [ "$actual_version" != "$release_tag" ]; then
    echo "Version mismatch: expected $release_tag, got $actual_version"
    exit 1
fi
