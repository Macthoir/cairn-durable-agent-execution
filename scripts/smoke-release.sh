set +e
release_tag=$1
if [ -z "$release_tag" ]; then
    echo "Release tag not specified"
    exit 1
fi

if ! curl --fail --location \
  --output cairn \
  "https://github.com/Macthoir/cairn-durable-agent-execution/releases/download/${release_tag}/cairn_${release_tag}_darwin_arm64"; then
    echo "Failed to download release tag ${release_tag}"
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
