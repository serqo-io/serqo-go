# Serqo Go SDK

Official Go client for the [Serqo Search API](https://serqo.io). Access real-time Google & Bing search results and keyword suggestions in clean JSON with zero proxy management.

Get **100 free requests** on [serqo.io](https://serqo.io).

[![Go Reference](https://pkg.go.dev/badge/github.com/serqo-io/serqo-go.svg)](https://pkg.go.dev/github.com/serqo-io/serqo-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## Installation

```sh
go get github.com/serqo-io/serqo-go
```

Requires Go 1.21 or later and uses only `net/http` from the standard library.

---

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/serqo-io/serqo-go"
)

func main() {
    client, err := serqo.NewClient(serqo.Options{
        APIKey: os.Getenv("SERP_API_KEY"),
    })
    if err != nil {
        log.Fatal(err)
    }

    // Run Google Search
    res, err := client.Search(context.Background(), serqo.SearchRequest{
        Q:      "open source ai agents",
        Engine: "google",
        Type:   "web",
        GL:     "us",
        HL:     "en",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Request ID: %s, Found %d results:\n", res.RequestID, len(res.Data.Results))
    for _, item := range res.Data.Results[:3] {
        fmt.Printf("- %s: %s\n", item["title"], item["link"])
    }
}
```

---

## Real-Time Search Suggestions (Autocomplete)

```go
// 26-Letter A-Z Alphabet Soup Expansion
alphabet, err := client.Autocomplete(context.Background(), serqo.AutocompleteRequest{
    Q:        "golang",
    Strategy: "alphabet",
    GL:       "us",
    HL:       "en",
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Discovered %d suggestions:\n", len(alphabet.Data.Suggestions))
for _, item := range alphabet.Data.Suggestions[:5] {
    fmt.Printf("- [%s] %s\n", item.Group, item.Keyword)
}
```

---

## Safe Retries with Idempotency

To prevent double-charging your account balance on network interruptions, use an idempotency key:

```go
res, err := client.SearchWithIdempotencyKey(ctx, query, "unique-uuid-key")
```

---

## Documentation & Support

- **Web Documentation**: [https://serqo.io/docs](https://serqo.io/docs)
- **API Reference**: [API.md](API.md)
- **Get API Key (100 Free Credits)**: [https://serqo.io](https://serqo.io)
- **License**: MIT
