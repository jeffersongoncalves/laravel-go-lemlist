![Laravel Go Lemlist](banners/laravel-go-lemlist.png)

# Laravel Go Lemlist

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-lemlist?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lemlist/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-lemlist/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lemlist/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-lemlist?style=flat-square)](LICENSE.md)

[lemlist](https://developer.lemlist.com) API client for [Laravel for Go](https://go.laravel.com): team, campaigns and stats, leads, unsubscribes, activities and webhooks.

Go port of [jeffersongoncalves/laravel-lemlist](https://github.com/jeffersongoncalves/laravel-lemlist).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-lemlist
```

```go
import lemlist "github.com/jeffersongoncalves/laravel-go-lemlist"

laravel.Options{
	Packages: []laravel.Package{lemlist.New()},
}
```

| Env | Default | |
|---|---|---|
| `LEMLIST_API_KEY` | | API key, sent as the basic-auth password |
| `LEMLIST_BASE_URL` | `https://api.lemlist.com/api` | |

## Usage

```go
l := lemlist.From(ctx)

l.Team(ctx)
l.Campaigns(ctx, lemlist.Page{Limit: 20})
l.Campaign(ctx, "cam_1")
l.CampaignStats(ctx, "cam_1")
l.ExportCampaign(ctx, "cam_1")

l.Leads(ctx, "cam_1", lemlist.Page{})
l.AddLead(ctx, "cam_1", "ann@acme.com", lemlist.Lead{FirstName: "Ann", CompanyName: "Acme"})
l.GetLead(ctx, "cam_1", "ann@acme.com")
l.DeleteLead(ctx, "cam_1", "ann@acme.com")

l.Unsubscribes(ctx, lemlist.Page{Offset: 100})
l.Unsubscribe(ctx, "bob@acme.com")
l.Resubscribe(ctx, "bob@acme.com")

l.Activities(ctx, "cam_1", "emailsOpened", lemlist.Page{Limit: 5}) // empty campaign/type: all

l.Webhooks(ctx)
l.CreateWebhook(ctx, "https://example.com/hook", "emailsReplied")
l.DeleteWebhook(ctx, "hoo_1")

l.Send(ctx, "GET", "/schedules", nil, nil) // any other endpoint
```

Errors come back as `error`: `*APIError` with lemlist's message, the status and the body, or the HTTP error. `lemlist.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
