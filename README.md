# music-recognition-api

[![CI](https://github.com/mikko-nieminen/music-recognition-api/actions/workflows/CI.yaml/badge.svg)](https://github.com/mikko-nieminen/music-recognition-api/actions/workflows/CI.yaml?query=branch%3Amain)
[![Test](https://github.com/mikko-nieminen/music-recognition-api/actions/workflows/Test.yaml/badge.svg)](https://github.com/mikko-nieminen/music-recognition-api/actions/workflows/Test.yaml?query=branch%3Amain)

HTTP API that identifies a recording from an uploaded audio file. Recognition is performed by [AudD](https://audd.io) through [AudD Go SDK](https://github.com/AudDMusic/audd-go).

## Requirements

- Go `1.27.5`
- An AudD API token from [dashboard.audd.io](https://dashboard.audd.io)

## Run

```bash
export AUDD_API_TOKEN="your-token"
go run ./cmd/server
```

Server startup fails if `AUDD_API_TOKEN` is empty. 

## Configuration

| Variable | Required | Description |
| --- | --- | --- |
| `AUDD_API_TOKEN` | yes | AudD API token used for recognition requests |

## API

### `GET /health`

Returns the process status and the version baked into the handler.

```bash
curl -sS http://localhost:8080/health
```

```json
{"status":"ok","version":"0.1.0"}
```

### `POST /v1/recognize`

Accepts `multipart/form-data` with one audio file field named `file`.

```bash
curl -sS -F "file=@/path/to/audio.mp3" http://localhost:8080/v1/recognize
```

A match returns JSON. Empty fields are omitted.

```json
{"artist":"Artist Name","title":"Track Title","releaseDate":"1999-10-26"}
```

| Status | Body |
| --- | --- |
| `400` | `{"error":"invalid multipart form"}` when the body is not multipart form data |
| `400` | `{"error":"missing file field"}` when `file` is absent |
| `404` | `{"error":"no match"}` when AudD finds no match |
| `502` | `{"error":"recognition failed"}` when AudD returns an error |
| `405` | plain text `method not allowed` for any method other than `POST` |

Unknown paths receive `404 Not Found`.

### Swagger UI

Open `http://localhost:8080/docs/` to explore and try the API. The UI reads the OpenAPI document from `/openapi.json`. 

## Container image

The image is a static binary on `scratch` and includes CA certificates for outbound HTTPS calls.

```bash
docker build -t music-recognition-api .
docker run --rm -p 8080:8080 -e AUDD_API_TOKEN="your-token" music-recognition-api
```

## License

[MIT](LICENSE)
