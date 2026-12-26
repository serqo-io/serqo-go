# Serqo Go SDK

Official Go client for the [Serqo Search API](https://serqo.io?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=readme_intro). Access real-time Google & Bing search results and keyword suggestions in clean JSON with zero proxy management.

New accounts get **500 one-time credits** on [serqo.io](https://serqo.io?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=readme_signup).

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
        APIKey: os.Getenv("SERQO_API_KEY"),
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
        fmt.Printf("- %s: %s\n", item["title"], item["url"])
    }
}
```

---

## Real-Time Search Suggestions (Autocomplete)

Supported strategies: `normal`, `direct`, `alphabet`, `questions`, `prepositions`, `intent`, `seo_matrix`, and `deep`.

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

To prevent double-charging your account balance on network interruptions, reuse the same idempotency key within 24 hours only for identical parameters. Different parameters with the same key return `409 IDEMPOTENCY_KEY_REUSED`.

```go
res, err := client.SearchWithIdempotencyKey(context.Background(), serqo.SearchRequest{
    Q:      "open source ai agents",
    Engine: "google",
    Type:   "web",
}, "unique-uuid-key")
```

---

## Search notes

Only `desktop` is supported for `Device`, and only `web`, `images`, `videos`, and `news` search types are currently available. Pass both `GL` and `HL` for fixed-market results. `SearchRequest` also accepts `Location`, `Uule`, `Cursor`, `Fields`, and `Mode`; do not combine `Cursor` with `Start`. Each page is billed separately, cache hits consume 0 credits at the default rate, and failed requests are not charged. See [API.md](API.md) for details.

---

## Documentation & Support

- **Web Documentation**: [https://serqo.io/docs](https://serqo.io/docs?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=readme_docs)
- **API Reference**: [API.md](API.md)
- **Pricing**: [https://serqo.io/pricing](https://serqo.io/pricing?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=readme_pricing)
- **Live API Benchmarks**: [https://serqo.io/benchmarks](https://serqo.io/benchmarks?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=readme_benchmarks)
- **Get API Key (500 one-time credits)**: [https://serqo.io/signin?mode=signup&next=%2Fconsole%2Fkeys](https://serqo.io/signin?mode=signup&next=%2Fconsole%2Fkeys&utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=readme_signup)
- **License**: MIT
