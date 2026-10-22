# Serqo Go SDK

Official Go client for the Serqo Search API. Requires Go 1.21 or later and uses `net/http` from the standard library.

## Install

```sh
go get github.com/serqo-io/serqo-go
```

The module path is the intended public import path. Publishing requires the GitHub repository to be created at that path. For local work, use this module directory directly.

## Quick start

```go
package main

import (
    "context"
    "log"
    "os"

    "github.com/serqo-io/serqo-go"
)

func main() {
    client, err := serqo.NewClient(serqo.Options{APIKey: os.Getenv("SERQO_API_KEY")})
    if err != nil { log.Fatal(err) }
    response, err := client.Search(context.Background(), serqo.SearchRequest{
        Q: "espresso machines", Engine: "google", Type: "web", GL: "us", HL: "en",
    })
    if err != nil { log.Fatal(err) }
    log.Printf("request %s: %d results", response.RequestID, len(response.Data.Results))
}
```

## Methods and errors

- `Search(ctx, query)` sends `POST /v1/search`; `SearchWithIdempotencyKey(ctx, query, key)` supports safe retries.
- `Engines(ctx)`, `Me(ctx)`, and `Health(ctx)` call the matching public endpoints.
- Every successful method returns an `Envelope[T]` with `RequestID`, `Data`, and `Meta`.
- API errors are `*APIError`; inspect `Status`, `Code`, `RequestID`, `Retryable`, and `Details`.

Pass a request context to control cancellation. Searches are not retried automatically; use the same idempotency key and parameters when retrying an uncertain request. See the [shared API reference](API.md) for all search parameters, response fields, and pagination behavior.
