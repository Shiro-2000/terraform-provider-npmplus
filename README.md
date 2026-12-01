# terraform-provider-npmplus

Terraform provider for [NPMplus](https://github.com/ZoeyVid/NPMplus).

Documentation for each resource is in [docs/](docs/) and on the
[Terraform Registry](https://registry.terraform.io/providers/shiro-2000/npmplus/latest/docs).

## Authentication

NPMplus does not issue bearer tokens. `POST /api/tokens` answers with an httpOnly,
`Secure`, `SameSite=Strict` cookie named `__Host-Http-token`, which has to be sent with every
request. The provider logs in once with username/password, keeps the cookie in a cookie jar and
logs in again automatically if the session expires (HTTP 401). NPMplus only sets the cookie over
HTTPS, so `url` must be `https://...` (default admin port is 81).

If the user has 2FA enabled, supply the current code via `totp_code`.

```hcl
terraform {
  required_providers {
    npmplus = { source = "shiro-2000/npmplus" }
  }
}

provider "npmplus" {
  url      = "https://npm.example.com:81" # NPMPLUS_URL
  username = "admin@example.com"          # NPMPLUS_USERNAME
  password = var.npm_password             # NPMPLUS_PASSWORD
  insecure = false                        # NPMPLUS_INSECURE (self-signed cert)
  # ca_cert   = file("ca.pem")
  # totp_code = "123456"                  # NPMPLUS_TOTP_CODE
}
```

Note: NPMplus rate limits logins to 5 per 5 minutes; the provider logs in once per run.

## Resources

| Resource | API |
|---|---|
| `npmplus_proxy_host` (incl. `locations`) | `/api/nginx/proxy-hosts` |
| `npmplus_redirection_host` | `/api/nginx/redirection-hosts` |
| `npmplus_dead_host` | `/api/nginx/dead-hosts` |
| `npmplus_stream` | `/api/nginx/streams` |
| `npmplus_access_list` | `/api/nginx/access-lists` |
| `npmplus_certificate` (Let's Encrypt; any change replaces it) | `/api/nginx/certificates` |

All resources support `terraform import <addr> <numeric id>`. Attribute names follow the API
with the `npmplus_` prefix dropped. Access list passwords are write-only (NPMplus never returns
them), so they cannot be imported or drift-detected.

Custom-uploaded certificates and user/settings management are not implemented yet.

## Development

Requires Go 1.26+ and Terraform (for generating docs).

```
go build -o terraform-provider-npmplus.exe .
go test ./...
go generate ./...   # regenerates docs/ from the schema and examples/
```

Use a `dev_overrides` block for `registry.terraform.io/shiro-2000/npmplus` in your CLI config to try it locally:

```hcl
provider_installation {
  dev_overrides { "registry.terraform.io/shiro-2000/npmplus" = "/path/to/your/build/dir" }
  direct {}
}
```

## Releasing

Push a tag such as `v0.1.0`. The Release workflow builds all platforms with GoReleaser, signs the
checksums with GPG and creates the GitHub release, which the Terraform Registry then picks up.
