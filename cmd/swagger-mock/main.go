package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/eresus-security-oss/swagger-mock/internal/config"
	"github.com/eresus-security-oss/swagger-mock/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "skill":
		fmt.Print(skill)
	case "serve":
		if err := serve(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func serve(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	configPath := flags.String("config", "swagger-mock.json", "path to swagger-mock.json")
	address := flags.String("addr", "127.0.0.1:8080", "HTTP listen address")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	return http.ListenAndServe(*address, server.New(cfg))
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: swagger-mock <serve|skill> [options]")
	fmt.Fprintln(os.Stderr, "  serve  Serve responses from swagger-mock.json")
	fmt.Fprintln(os.Stderr, "  skill  Print instructions for an AI agent authoring swagger-mock.json")
}

const skill = `---
name: swagger-mock
description: Create a coherent swagger-mock.json from a Swagger or OpenAPI document.
---

# Authoring swagger-mock.json

Read the user's Swagger/OpenAPI document and create a swagger-mock.json next to it.
The file configures the swagger-mock in-memory server; this command only provides
these instructions and does not read the API document or generate files itself.

## Workflow

1. Inspect paths, methods, parameters, request/response schemas, examples, enums,
   required fields, and reusable schema references in the API document.
2. Identify entities and likely relationships from IDs, foreign keys, and nested
   schemas. Use stable, plausible values and keep related records consistent.
3. Create config version 1 with cache entries and routes. Cache keys are strings;
   values may be any JSON value. An optional ttl duration (such as 5m or
   30s) expires the entry after that duration.
4. Reference a cache entry inside any JSON value with an object of the form
   {"$ref":"cache-key"}. This allows routes and records to share one canonical value.
   References may point to other cache entries. Avoid reference cycles.
5. Define each route with an HTTP method, a path, and a JSON response. Use
   path templates such as /users/{id} when the route should match any single segment.
6. Check that the JSON is valid, every reference resolves, routes match the API's
   intended operations, and response shapes follow the documented schemas.
7. Summarize assumptions where the API document leaves behavior or relationships
   ambiguous. Do not imply inferred details are specified by the API.

## Example

JSON example:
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
`
