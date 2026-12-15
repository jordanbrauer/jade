# Releasing

`jade` is a Go module published from Git tags. There is no separate upload step
to the Go module proxy: pushing a semantic-version tag makes that module
version available to `proxy.golang.org` and to any other configured proxy.
A GitHub Release with notes is optional for installation and is automated by
`.github/workflows/release.yml`.

## Versioning

Use semantic version tags in the form `vMAJOR.MINOR.PATCH`, optionally followed
by a prerelease suffix such as `-rc.1`:

```text
v0.1.0
v0.2.0-rc.1
v1.0.0
```

The module path in `go.mod` is `github.com/jordanbrauer/jade`, so `v0.x.y` and
`v1.x.y` tags use the current path. A `v2.0.0` or later release requires the Go
major-version module path suffix (`github.com/jordanbrauer/jade/v2`, etc.) and
a matching `go.mod` module declaration before tagging.

## Release steps

From a clean checkout of the commit to release:

1. Run the verification gates:

   ```bash
   gofmt -l .
   go vet ./...
   go build ./...
   go test -race -count=1 ./...
   ```

2. Create an annotated semantic-version tag on that commit:

   ```bash
   VERSION=v0.1.0
   git tag -a "$VERSION" -m "jade $VERSION"
   git push origin "$VERSION"
   ```

   Pushing the tag is the release action. Go module consumers can install it
   once the tag is available in the repository and the module proxy has
   indexed it:

   ```bash
   go get github.com/jordanbrauer/jade@v0.1.0
   ```

3. Optionally verify proxy discovery from a module or with `go list`:

   ```bash
   GOPROXY=https://proxy.golang.org go list -m -versions github.com/jordanbrauer/jade
   go mod download github.com/jordanbrauer/jade@v0.1.0
   ```

   The proxy fetches a new tag on demand, so the first request may take a
   moment.

4. Optional GitHub Release: pushing a `v*.*.*` tag triggers the release
   workflow. It validates the semver tag and module major version, repeats the
   verification gates, and creates a GitHub Release titled `jade <tag>` with
   generated notes plus the `go get` install command. The release step is
   idempotent: if a release for the tag already exists, the workflow leaves it
   unchanged. To create a release manually instead:

   ```bash
   VERSION=v0.1.0
   gh release create "$VERSION" \
     --verify-tag \
     --title "jade $VERSION" \
     --notes "Install this release with \`go get github.com/jordanbrauer/jade@$VERSION\`." \
     --generate-notes
   ```

## Notes

- Do not move or delete a published tag; publish a new semantic version instead.
- The tag is the source of truth for module consumers. A GitHub Release adds
  human-readable notes but is not required for installation from the Go module
  proxy.
- Prerelease tags are published as GitHub prereleases by the workflow and are
  installed by requesting the exact version (for example
  `go get github.com/jordanbrauer/jade@v0.2.0-rc.1`).
