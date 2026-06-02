# goto

A minimal URL shortener written to interface with curl

# Running

```
make run
```

or use `make build` to build a docker image and add it to your compose file

# Usage

## Create a short URL

```sh
curl http://www.example.com:8000 \
    -H "Content-Type: application/json" \
    -d '{"url", "http://www.example.com", "title": "Example"}'
```

`title` is optional, responds with the generated token

```json
{"url_token", "Ab3xY9"}
```

## Goto a short URL

```sh
curl -L http://www.example.com:8000/Ab3xY9
```

Or just use the link in your browser

## View stats

```sh
curl http://www.example.com:8000/Ab3xY9/stats
```

returns a plain-text dashboard with the title, URL, and click counts over the last 24 hours and 7 days

```txt
┌─────────────────────────────────┐
│  Example                        │
├─────────────────────────────────┤
│  Token  Ab3xY9                  │
│  URL    http://www.example.com  │
├────────────────┬────────────────┤
│  24h clicks    │  7d clicks     │
│  42            │  362           │
└────────────────┴────────────────┘
```
