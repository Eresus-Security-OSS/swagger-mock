# swagger-mock

Serve deterministic mock API responses from a `swagger-mock.json` file. Reuse records across endpoints so related responses stay consistent.

## Install

With Go 1.26.11 or later, run this from a checkout:

```sh
go install ./cmd/swagger-mock
```

Make sure Go's binary directory (`GOBIN`, or `$(go env GOPATH)/bin` by default) is on your `PATH`.

## Quickstart

From the repository root, start the users-and-orders mock:

```sh
swagger-mock serve examples/users-orders/swagger-mock.json
```

In another terminal, request the user and the order:

```sh
curl -fsS http://127.0.0.1:8080/users/1
curl -fsS http://127.0.0.1:8080/orders/7
```

The order embeds the same user returned by `/users/1`. Both responses resolve the `users/1` cache entry, so editing that entry and restarting the server changes both responses.

The example pairs an [OpenAPI document](examples/users-orders/openapi.yaml) with a [mock config](examples/users-orders/swagger-mock.json). The server reads only the config.

## Mock configuration

- Set `version` to `1`.
- Use `routes` to map each HTTP `method` and `path` to a JSON `response`. The optional `status` defaults to `200`.
- Use `cache` for named JSON values. A `{"$ref":"users/1"}` object in a response or cache value resolves to the named cache entry. An optional `ttl`, such as `5m`, starts when the server starts.
- A path template such as `/users/{id}` matches any single segment. It does not use the matched value to select a record.

## Serve options

`--host` defaults to `127.0.0.1` and `--port` defaults to `8080`. Put options before the config path:

```sh
swagger-mock serve --host 127.0.0.1 --port 8081 examples/users-orders/swagger-mock.json
```

Use `--addr` instead if you prefer to specify the host and port together. Do not combine it with `--host` or `--port`.

## Install the agent skill

From your project's root, run:

```sh
swagger-mock install-skill
```

This installs `.agents/skills/swagger-mock/SKILL.md` for agents that discover project skills there. It leaves a different existing file untouched. Ask your agent to use the `swagger-mock` skill with your Swagger or OpenAPI document to author `swagger-mock.json`. The installer does not read the API document or generate the config.
