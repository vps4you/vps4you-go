# vps4you-go

Official zero-dependency Go 1.24 SDK for the [VPS4You REST API v2](https://vps4you.hu/openapi.yaml), designed as a clean foundation for automation tools and the future Terraform provider.

## Installation

```bash
go get github.com/vps4you/vps4you-go/v2@v2.2.0
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	vps4you "github.com/vps4you/vps4you-go/v2"
)

func main() {
	client, err := vps4you.NewClient(os.Getenv("VPS4YOU_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	list, err := client.VPS.List(context.Background(), &vps4you.ListOptions{PerPage: 25})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Found %d servers\n", len(list.Data))
}
```

## Security Defaults

- HTTPS required by default (`http://` allowed only for localhost or `WithAllowInsecureHTTP(true)`).
- TLS 1.2 minimum enforced; certificate verification is never disabled.
- `Client.String()` redacts the API key.
- Cross-origin redirects strip the `Authorization` header (up to 5 redirects).
- Response bodies are capped at 16 MiB by default.
- Retries (`429`, `502`, `503`, `504`) respect `Retry-After` (capped at 60s) and never retry non-idempotent `POST`/`PATCH` without `IdempotencyKey`.

## Testing

```bash
go vet ./...
go test -v ./...
```

## License

MIT
