# swagger-mock

Serve deterministic mock API responses from a `swagger-mock.json` file.

## Quickstart

From the repository root, start the users-and-orders mock:

```sh
go run ./cmd/swagger-mock serve -config examples/users-orders/swagger-mock.json
```

In another terminal, request the user and the order:

```sh
curl -fsS http://127.0.0.1:8080/users/1
curl -fsS http://127.0.0.1:8080/orders/7
```

The order embeds the same user returned by `/users/1`. Both responses resolve the `users/1` cache entry, so editing that entry and restarting the server changes both responses.

The example pairs an [OpenAPI document](examples/users-orders/openapi.yaml) with a [mock config](examples/users-orders/swagger-mock.json). The server reads only the config. To get instructions for an AI agent to author a config from your own API document, run `go run ./cmd/swagger-mock skill`.
