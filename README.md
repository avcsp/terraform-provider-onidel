# terraform-provider-onidel

Terraform provider for [Onidel Cloud](https://onidel.com).

## Resources

- `onidel_vpc`

## Development

```shell
go build ./...
go vet ./...
```

## Release

Push a `vX.Y.Z` tag — the `release` workflow builds and signs artifacts via
GoReleaser and publishes a GitHub Release, which the Terraform Registry
ingests automatically.
