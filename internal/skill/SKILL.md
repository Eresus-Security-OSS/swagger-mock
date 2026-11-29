---
name: swagger-mock
description: Create a coherent swagger-mock.json from a Swagger or OpenAPI document.
---

# Authoring swagger-mock.json

Read the user's Swagger/OpenAPI document and create a `swagger-mock.json` next to it. The server reads this config, not the API document.

## Workflow

1. Inspect paths, methods, parameters, request/response schemas, examples, enums,
   required fields, and reusable schema references in the API document.
2. Identify entities and likely relationships from IDs, foreign keys, and nested
   schemas. Use stable, plausible values and keep related records consistent.
3. Create config version 1 with cache entries and routes. Cache keys are strings;
   values may be any JSON value. An optional `ttl` duration (such as `5m` or
   `30s`) expires the entry that long after server startup.
4. Reference a cache entry inside any JSON value with an object of the form
   `{"$ref":"cache-key"}`. This allows routes and records to share one canonical value.
   References may point to other cache entries. Avoid reference cycles.
5. Define each route with an HTTP method, a path, and a JSON response. Use
   path templates such as `/users/{id}` when the route should match any single segment.
6. Check that the JSON is valid, every reference resolves, routes match the API's
   intended operations, and response shapes follow the documented schemas.
7. Summarize assumptions where the API document leaves behavior or relationships
   ambiguous. Do not imply inferred details are specified by the API.

## Example

```json
{
  "version": 1,
  "cache": {
    "users/1": { "value": { "id": 1, "name": "Ada" } },
    "orders/7": {
      "value": { "id": 7, "user": { "$ref": "users/1" }, "total": 24.5 },
      "ttl": "5m"
    }
  },
  "routes": [
    { "method": "GET", "path": "/users/1", "response": { "$ref": "users/1" } },
    { "method": "GET", "path": "/orders/7", "response": { "$ref": "orders/7" } }
  ]
}
```
