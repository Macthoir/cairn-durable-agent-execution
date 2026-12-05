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

On macOS Apple Silicon, install GitHub CLI (`gh`) and authenticate with
`gh auth login` using an account with access to this repository. The repository
is private, so an unauthenticated browser download URL can return HTTP 404
even when the release exists.

`gh` is a dependency of the download and smoke-check tooling. The Cairn binary
does not require it to build or run, and it adds no Go module dependencies.

For an existing published tag, download into a fresh temporary directory:

```sh
release_tag=v0.1.0
download_dir=$(mktemp -d)
cd "$download_dir"
gh release download "$release_tag" \
  --repo Macthoir/cairn-durable-agent-execution \
  --pattern "cairn_${release_tag}_darwin_arm64" \
  --output cairn
chmod +x cairn
./cairn version
```

The command must exit successfully and print the exact tag followed by a
newline. The downloaded raw binary needs `chmod +x` before execution.

To automate downloading and checking both the command's exit status and its
reported version, run the smoke script from a fresh temporary directory.
Starting at the repository root:

```sh
smoke_script="$PWD/scripts/smoke-release.sh"
smoke_dir=$(mktemp -d)
cd "$smoke_dir"
bash "$smoke_script" v0.1.0
```

The script writes `cairn` to its working directory and uses `--clobber` to
replace an existing download on repeated runs. A fresh directory keeps this
file separate from other local files. A local cross-build alone does not
complete release verification.
