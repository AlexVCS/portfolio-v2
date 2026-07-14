# Alex Curtis-Slep — Portfolio v2

A five-direction portfolio review built with [goFastr](https://github.com/DonaldMurillo/gofastr). Every concept uses the same verified biography, project history, links, imagery, and technology stack while exploring a genuinely different design system.

[Open the live design review](https://alex-curtis-slep-portfolio-v2.onrender.com/)

The review deployment is intentionally marked `noindex, nofollow`. It does not replace or configure the production portfolio domain.

## Concepts

| Route | Direction |
| --- | --- |
| `/` | Review index and concept picker |
| `/concept/editorial-workshop` | Warm editorial studio with oversized serif typography |
| `/concept/night-signal` | Electric, cinematic command-center interface |
| `/concept/swiss-index` | Precise black, red, and white typographic index |
| `/concept/sticker-desk` | Playful tactile desktop with stickers and paper layers |
| `/concept/soft-industrial` | Muted product-engineering system with technical details |

## Run locally

Go 1.26.5 or newer is required.

```sh
go run .
```

Open <http://localhost:8080>. Set `PORT` to use another port.

## Verify

```sh
gofmt -w .
go vet ./...
go test ./...
go build ./...
docker build -t portfolio-v2 .
```

CI repeats formatting, vet, race-enabled tests, binary compilation, and the container build on each push and pull request.

## Deploy

The included `render.yaml` defines a free Render Docker web service with `/readyz` as its health check. The application embeds all site assets into a single Go binary and listens on Render's `PORT` environment variable.

## Content and assets

Portfolio copy, project links, and screenshots were migrated from [Alex-Curtis-Slep-Portfolio](https://github.com/AlexVCS/Alex-Curtis-Slep-Portfolio). Fonts are self-hosted under their included SIL Open Font License files in `static/fonts/licenses`.
