## Contributing

### Requirements

- Go, the version in `go.mod`
- GNU Make
- Docker (optional)
- OPNsense Box with admin access

### Environment

This guide is for osx and Linux.

### Create API key and secret in OPNsense

`SYSTEM>ACCESS>USERS>[user]>API KEYS`

[OPNsense Documentation](https://docs.opnsense.org/development/how-tos/api.html#creating-keys)

### Run the exporter locally

```bash
OPS_ADDRESS="ops.example.com" OPS_API_KEY=your-api-key OPS_API_SECRET=your-api-secret make local-run
```

- test it

```bash
curl http://localhost:8080/metrics
```

### Before PR

- Make sure to sync the vendor if the dependencies have changed. CI builds from `vendor/` only, with `GOFLAGS=-mod=vendor`, `GOPROXY=off` and `GOTOOLCHAIN=local`. A dependency missing from `vendor/` fails CI.

```bash
make sync-vendor
```

- Make sure to run the tests and linters.

```bash
make test
make lint
```

- Never commit secrets. The `Gitleaks` workflow scans the full git history on every push and pull request, with the rules in `.gitleaks.toml`. To scan locally with [gitleaks](https://github.com/gitleaks/gitleaks) installed:

```bash
gitleaks git --redact --verbose .
```

### Workflows

- Every action is pinned to a full commit SHA, with the release in a comment: `uses: actions/checkout@<sha> # v7.0.1`. To bump one, take the commit SHA of the new release tag and update both.
- Tools the workflows download are pinned too: gitleaks by version and sha256, golangci-lint and goreleaser by version.
- `setup-go` reads the Go version from `go.mod`. To bump Go, change `go.mod` and the `golang:` image in the `Dockerfile` together.
- `permissions` stay read only. A job that needs a write scope sets it on the job, with a comment that says why.
- Lint workflow changes:

```bash
docker run --rm -v "$PWD:/repo:ro" -w /repo rhysd/actionlint:latest
docker run --rm -v "$PWD:/repo:ro" -w /repo ghcr.io/zizmorcore/zizmor:latest --offline .github/workflows
```

### Release

The git tag is the version. Push a tag on `main`:

```bash
git tag v0.0.24
git push origin v0.0.24
```

The `Release` workflow builds the archives with goreleaser and `CI` pushes the image to `ghcr.io/athennamind/opnsense-exporter`. Both stamp the tag without the `v`, so `opnsense-exporter --version` prints `0.0.24`.
