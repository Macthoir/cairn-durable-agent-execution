# Build and release Cairn

The first release supports macOS Apple Silicon (`darwin/arm64`).

## Local development

From the repository root:

```sh
go test -race ./...
go build -o bin/cairn ./cmd/cairn
./bin/cairn version
```

A normal build reports `dev`. Release builds set the string variable
`pkg/version.Version` to the tag with the Go linker's `-X` option.

## Publish a release

After the release changes have been committed and pushed, tag the intended
commit using a version such as `v0.1.0`:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The Release workflow checks out that tagged commit. Its `checks` job validates
the `vMAJOR.MINOR.PATCH` tag, checks formatting, runs vet and race tests, and
cross-compiles the macOS ARM64 executable on Linux. The binary is passed to
the next job through an Actions artifact, an intermediate file stored for the
workflow run. Linux tests do not prove the macOS binary runs; verify that by
downloading it on the supported Mac.

The `publish` job has `needs: checks`, so a failed check or build prevents
publication. It downloads the binary from this same workflow run and attaches
it to a GitHub Release. Only this job receives `contents: write`, which permits
creating the release and uploading its asset. The checks job has read access.

The ordinary Go CI workflow also builds the executable. Its race tests remain
PR-only; the Release workflow runs its own race tests on every matching tag.

## Download and verify

On macOS Apple Silicon, with an existing published tag:

```sh
release_tag=v0.1.0
curl --fail --location \
  --output cairn \
  "https://github.com/Macthoir/cairn-durable-agent-execution/releases/download/${release_tag}/cairn_${release_tag}_darwin_arm64"
chmod +x cairn
./cairn version
```

The command must exit successfully and print the exact tag followed by a
newline. The downloaded raw binary needs `chmod +x` before execution.

The learner's smoke script should automate downloading a selected tag and
checking both the command's exit status and its reported version. A local
cross-build alone does not complete that release verification.
