<p align="center">
<img width="256" height="256" src="_logo/logo.svg" alt="ogen svg logo">
</p>

# ogen [![Go Reference](https://img.shields.io/badge/go-pkg-00ADD8)](https://pkg.go.dev/github.com/ogen-go/ogen#section-documentation) [![codecov](https://img.shields.io/codecov/c/github/ogen-go/ogen?label=cover)](https://codecov.io/gh/ogen-go/ogen) [![stable](https://img.shields.io/badge/-stable-brightgreen)](https://go-faster.org/docs/projects/status#stable)

OpenAPI v3 Code Generator for Go.

- [Getting started](https://ogen.dev/docs/intro)
- [Sample project](https://github.com/ogen-go/example)
- [Security policy](https://github.com/ogen-go/ogen/blob/-/SECURITY.md)
- [Telegram group `@ogen_dev`](https://t.me/ogen_dev)

# Install

```console
go install -v github.com/ogen-go/ogen/cmd/ogen@latest
```

# Usage

```go
//go:generate go run github.com/ogen-go/ogen/cmd/ogen --target target/dir -package api --clean schema.json
```

or using container:
```shell
docker run --rm \
  --volume ".:/workspace" \
  ghcr.io/ogen-go/ogen:latest --target workspace/petstore --clean workspace/petstore.yml
```

# Features

- No reflection or `interface{}`
  - The json encoding is code-generated, optimized and uses [go-faster/jx](https://github.com/go-faster/jx) for speed and overcoming `encoding/json` limitations
  - Validation is code-generated according to spec
- Code-generated static radix router
- No more boilerplate
  - Structures are generated from OpenAPI v3 specification
  - Arguments, headers, url queries are parsed according to specification into structures
  - String formats like `uuid`, `date`, `date-time`, `uri` are represented by go types directly
- Statically typed client and server
- Convenient support for optional, nullable and optional nullable fields
  - No more pointers
  - Generated Optional[T], Nullable[T] or OptionalNullable[T] wrappers with helpers
  - Special case for array handling with `nil` semantics relevant to specification
    - When array is optional, `nil` denotes absence of value
    - When nullable, `nil` denotes that value is `nil`
    - When required, `nil` currently the same as `[]`, but is actually invalid
    - If both nullable and required, wrapper will be generated (TODO)
- Support for untyped parameters (any)
  - Parameters with no `type` specified in schema are represented as Go `any`
  - Decoded as strings from URI (path, query, header, cookie)
  - Client encoding uses `fmt.Sprint` for flexible value conversion
  - Useful for legacy APIs or dynamic parameter types
- Generated sum types for oneOf
  - Primitive types (`string`, `number`) are detected by type
  - Discriminator field is used if defined in schema
  - Type is inferred by unique fields if possible
    - Field name discrimination: variants with different field names
    - Field type discrimination: variants with same field names but different types (e.g., `{id: string}` vs `{id: integer}`)
    - Field value discrimination: variants with same field names and types but different enum values
- Extra Go struct field tags in the generated types
- OpenTelemetry tracing and metrics
- Server-Sent Events (SSE) support

Example generated structure from schema:

```go
// Pet describes #/components/schemas/Pet.
type Pet struct {
	Birthday     time.Time     `json:"birthday"`
	Friends      []Pet         `json:"friends"`
	ID           int64         `json:"id"`
	IP           net.IP        `json:"ip"`
	IPV4         net.IP        `json:"ip_v4"`
	IPV6         net.IP        `json:"ip_v6"`
	Kind         PetKind       `json:"kind"`
	Name         string        `json:"name"`
	Next         OptData       `json:"next"`
	Nickname     NilString     `json:"nickname"`
	NullStr      OptNilString  `json:"nullStr"`
	Rate         time.Duration `json:"rate"`
	Tag          OptUUID       `json:"tag"`
	TestArray1   [][]string    `json:"testArray1"`
	TestDate     OptTime       `json:"testDate"`
	TestDateTime OptTime       `json:"testDateTime"`
	TestDuration OptDuration   `json:"testDuration"`
	TestFloat1   OptFloat64    `json:"testFloat1"`
	TestInteger1 OptInt        `json:"testInteger1"`
	TestTime     OptTime       `json:"testTime"`
	Type         OptPetType    `json:"type"`
	URI          url.URL       `json:"uri"`
	UniqueID     uuid.UUID     `json:"unique_id"`
}
```

Example generated server interface:

```go
// Server handles operations described by OpenAPI v3 specification.
type Server interface {
	PetGetByName(ctx context.Context, params PetGetByNameParams) (Pet, error)
	// ...
}
```

Example generated client method signature:

```go
type PetGetByNameParams struct {
    Name string
}

// GET /pet/{name}
func (c *Client) PetGetByName(ctx context.Context, params PetGetByNameParams) (res Pet, err error)
```

## Generics

Instead of using pointers, `ogen` generates generic wrappers.

For example, `OptNilString` is `string` that is optional (no value) and can be `null`.

```go
// OptNilString is optional nullable string.
type OptNilString struct {
	Value string
	Set   bool
	Null  bool
}
```

Multiple convenience helper methods and functions are generated, some of them:

```go
func (OptNilString) Get() (v string, ok bool)
func (OptNilString) IsNull() bool
func (OptNilString) IsSet() bool
func (OptNilString) IsEmpty() bool

func NewOptNilString(v string) OptNilString
```

## Recursive types

If `ogen` encounters recursive types that can't be expressed in go, pointers are used as fallback.

## Sum types

For `oneOf` sum-types are generated. `ID` that is one of `[string, integer]` will be represented like that:

```go
type ID struct {
	Type   IDType
	String string
	Int    int
}

// Also, some helpers:
func NewStringID(v string) ID
func NewIntID(v int) ID
```

### Discriminator Inference

ogen automatically infers how to discriminate between oneOf variants using several strategies:

**1. Type-based discrimination** (for primitive types)

Variants with different JSON types are discriminated by checking the JSON type at runtime:

```json
{
  "oneOf": [
    {"type": "string"},
    {"type": "integer"}
  ]
}
```

**2. Explicit discriminator** (when discriminator field is specified)

When a discriminator field is defined in the schema, ogen uses it directly:

```json
{
  "oneOf": [...],
  "discriminator": {
    "propertyName": "type",
    "mapping": {"user": "#/components/schemas/User", ...}
  }
}
```

**3. Field-based discrimination** (automatic inference from unique fields)

ogen analyzes the fields in each variant to find discriminating characteristics:

- **Field name discrimination**: Variants have different field names

```json
{
  "oneOf": [
    {"type": "object", "required": ["userId"], "properties": {"userId": {"type": "string"}}},
    {"type": "object", "required": ["orderId"], "properties": {"orderId": {"type": "string"}}}
  ]
}
```

- **Field type discrimination**: Variants have fields with the same name but different types

```json
{
  "oneOf": [
    {
      "type": "object",
      "required": ["id", "value"],
      "properties": {
        "id": {"type": "string"},
        "value": {"type": "string"}
      }
    },
    {
      "type": "object",
      "required": ["id", "value"],
      "properties": {
        "id": {"type": "integer"},
        "value": {"type": "number"}
      }
    }
  ]
}
```

In this case, ogen checks the JSON type of the `id` field at runtime to determine which variant to decode.

- **Field value discrimination**: Variants have fields with the same name and type but different enum values

```json
{
  "oneOf": [
    {
      "type": "object",
      "required": ["status"],
      "properties": {
        "status": {"type": "string", "enum": ["active", "pending"]}
      }
    },
    {
      "type": "object",
      "required": ["status"],
      "properties": {
        "status": {"type": "string", "enum": ["inactive", "deleted"]}
      }
    }
  ]
}
```

In this case, ogen checks the actual string value of the `status` field at runtime and matches it against each variant's enum values. The enum values must be disjoint (non-overlapping) for this to work. If enum values overlap, ogen will report an error and suggest using an explicit discriminator.

## Const values

ogen supports the JSON Schema [`const`](https://json-schema.org/understanding-json-schema/reference/generic#constant-values) keyword, which specifies that a field must have a fixed value (introduced in [JSON Schema draft 6](https://json-schema.org/draft-06/json-schema-release-notes.html) and supported in OpenAPI 3.0+). When a field has a `const` value, it is encoded directly in the generated JSON encoder without requiring the struct field to be set.

### Example schema with const values

```yaml
components:
  schemas:
    ErrorResponse:
      type: object
      properties:
        code:
          type: integer
          const: 400
        status:
          type: string
          const: "error"
        message:
          type: string
```

### Generated code

The generated struct includes the field, but the encoder hardcodes the const value:

```go
type ErrorResponse struct {
    Code    int64  `json:"code"`    // const: 400
    Status  string `json:"status"`  // const: "error"
    Message string `json:"message"`
}

func (s *ErrorResponse) encodeFields(e *jx.Encoder) {
    {
        e.FieldStart("code")
        e.Int64(400)  // Const value encoded directly
    }
    {
        e.FieldStart("status")
        e.Str("error")  // Const value encoded directly
    }
    {
        e.FieldStart("message")
        e.Str(s.Message)  // Regular field
    }
}
```

### Benefits

- **Simplified initialization**: You don't need to set const fields when creating struct instances
- **Type safety**: Const values are validated at code generation time
- **Performance**: Const values are encoded directly without runtime lookups
- **Works with allOf**: Const values are preserved when merging schemas with `allOf`

### Supported const value types

- Primitives: `integer`, `number`, `string`, `boolean`
- Special values: `null`, empty strings (`""`), zero values (`0`, `false`)
- Complex types: `object`, `array` (when specified in schema)

## Multiple Response Content Types

For responses with multiple possible content types, a parameter is automatically added to represent the HTTP Accept header.
If desired, the generated server can use this parameter to pick a response format, and the generated client can use this parameter to set the Accept header.
Existing parameters remain untouched, and if a parameter is explicitly defined for the Accept header, no automatic parameter is generated.

`MatchesContentType` follows the Accept header semantics: a request without the header accepts any media type,
wildcards like `text/*` are supported, and a media range without parameters matches a media type with any parameters.
Quality weights (`q=`) are ignored, so the server decides the preferred format by the order of checks.

Given the following OpenAPI spec:

```yaml
openapi: 3.0.3
paths:
  /multipleContentTypes:
    get:
      operationId: multipleContentTypes
      responses:
        "200":
          description: "OK"
          content:
            application/octet-stream:
              schema:
                type: string
                format: binary
            application/json:
              schema:
                type: object
                properties:
                  data:
                    type: string
                required:
                  - "data"
```

The server can handle the Accept header like this:

```go
func (h HandlerImplementation) MultipleContentTypesWithoutParameters(ctx context.Context, params api.MultipleContentTypesParams) (api.MultipleContentTypesRes, error) {
	if params.Accept.MatchesContentType(api.MediaTypeApplicationOctetStream) {
		return &api.MultipleContentTypesOKApplicationOctetStream{
			Data: bytes.NewBufferString("byte content"),
		}, nil
	} else if params.Accept.MatchesContentType(api.MediaTypeApplicationJSON) {
		return &api.MultipleContentTypesOKApplicationJSON{
			Data: "json data",
		}, nil
	} else {
		// Local error type which may be used in convenient errors to generate an appropriate response
		return nil, errNotAcceptable
	}
}
```

And the client can set it like this:

```go
r, err := client.MultipleContentTypes(ctx, api.MultipleContentTypesParams{
	Accept: http.AcceptHeaderNew(api.MediaTypeApplicationOctetStream),
})
res, ok := r.(*api.MultipleContentTypesOKApplicationOctetStream)
if !ok {
	// Wrong type
}
// Handle content
```

## Extension properties

OpenAPI enables [Specification Extensions](https://spec.openapis.org/oas/v3.1.0#specification-extensions),
which are implemented as patterned fields that are always prefixed by `x-`.

### Server name

Optionally, server name can be specified by `x-ogen-server-name`, for example:

```json
{
  "openapi": "3.0.3",
  "servers": [
    {
      "x-ogen-server-name": "production",
      "url": "https://{region}.example.com/{val}/v1",
    },
    {
      "x-ogen-server-name": "prefix",
      "url": "/{val}/v1",
    },
    {
      "x-ogen-server-name": "const",
      "url": "https://cdn.example.com/v1"
    }
  ],
(...)
```

### Custom type name

Optionally, type name can be specified by `x-ogen-name`, for example:

```json
{
  "$schema": "http://json-schema.org/draft-04/schema#",
  "type": "object",
  "x-ogen-name": "Name",
  "properties": {
    "foobar": {
      "$ref": "#/$defs/FooBar"
    }
  },
  "$defs": {
    "FooBar": {
      "x-ogen-name": "FooBar",
      "type": "object",
      "properties": {
        "foo": {
          "type": "string"
        }
      }
    }
  }
}
```

### Custom field name

Optionally, type name can be specified by `x-ogen-properties`, for example:

```yaml
components:
  schemas:
    Node:
      type: object
      properties:
        parent:
          $ref: "#/components/schemas/Node"
        child:
          $ref: "#/components/schemas/Node"
      x-ogen-properties:
        parent:
          name: "Prev"
        child:
          name: "Next"
```

The generated source code looks like:

```go
// Ref: #/components/schemas/Node
type Node struct {
    Prev *Node `json:"parent"`
    Next *Node `json:"child"`
}
```

### Extra struct field tags

Optionally, additional Go struct field tags can be specified by `x-oapi-codegen-extra-tags`, for example:

```yaml
components:
  schemas:
    Pet:
      type: object
      required:
        - id
      properties:
        id:
          type: integer
          format: int64
          x-oapi-codegen-extra-tags:
            gorm: primaryKey
            valid: customIdValidator
```

The generated source code looks like:

```go
// Ref: #/components/schemas/Pet
type Pet struct {
    ID   int64     `gorm:"primaryKey" valid:"customNameValidator" json:"id"`
}
```

### Streaming JSON encoding

By default, ogen loads the entire JSON body into memory before decoding it.
Optionally, streaming JSON encoding can be enabled by `x-ogen-json-streaming`, for example:

```yaml
requestBody:
  required: true
  content:
    application/json:
      x-ogen-json-streaming: true
      schema:
        type: array
        items:
          type: number
```

### Custom validation

Optionally, custom validation can be specified by `x-ogen-validate`, for example:

```yaml
components:
  schemas:
    Product:
      type: object
      properties:
        name:
          type: string
          x-ogen-validate:
            minWords: 2
        tags:
          type: array
          items:
            type: string
          x-ogen-validate:
            uniqueItems: true
        metadata:
          type: object
          additionalProperties: true
          x-ogen-validate:
            fieldCount:
              min: 1
              max: 10
```

Custom validators must be registered before validation is performed:

```go
import "github.com/ogen-go/ogen/validate"

// Register validators
validate.RegisterValidator("minWords", func(value any, params any) error {
    // ... validate minimum word count
})

validate.RegisterValidator("uniqueItems", func(value any, params any) error {
    // ... validate array has no duplicate items
})

validate.RegisterValidator("fieldCount", func(value any, params any) error {
    // ... validate object field count within min/max range
})
```

### Operation groups

Optionally, operations can be grouped so a handler interface will be generated for each group of operations.
This is useful for organizing operations for large APIs.

The group for operations on a path or individual operations can be specified by `x-ogen-operation-group`, for example:

```yaml
paths:
  /images:
    x-ogen-operation-group: Images
    get:
      operationId: listImages
      ...
  /images/{imageID}:
    x-ogen-operation-group: Images
    get:
      operationId: getImageByID
      ...
  /users:
    x-ogen-operation-group: Users
    get:
      operationId: listUsers
      ...
```

The generated handler interfaces look like this:

```go
// x-ogen-operation-group: Images
type ImagesHandler interface {
    ListImages(ctx context.Context, req *ListImagesRequest) (*ListImagesResponse, error)
    GetImageByID(ctx context.Context, req *GetImagesByIDRequest) (*GetImagesByIDResponse, error)
}

// x-ogen-operation-group: Users
type UsersHandler interface {
    ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error)
}

type Handler interface {
    ImagesHandler
    UsersHandler
    // All un-grouped operations will be on this interface
}
```

## JSON

Code generation provides very efficient and flexible encoding and decoding of json:

```go
// Decode decodes Error from json.
func (s *Error) Decode(d *jx.Decoder) error {
	if s == nil {
		return errors.New("invalid: unable to decode Error to nil")
	}
	return d.ObjBytes(func(d *jx.Decoder, k []byte) error {
		switch string(k) {
		case "code":
			if err := func() error {
				v, err := d.Int64()
				s.Code = int64(v)
				if err != nil {
					return err
				}
				return nil
			}(); err != nil {
				return errors.Wrap(err, "decode field \"code\"")
			}
		case "message":
			if err := func() error {
				v, err := d.Str()
				s.Message = string(v)
				if err != nil {
					return err
				}
				return nil
			}(); err != nil {
				return errors.Wrap(err, "decode field \"message\"")
			}
		default:
			return d.Skip()
		}
		return nil
	})
}
```

## SSE

Server-Sent Events (SSE) code generation is supported in ogen for `text/event-stream`
responses, following the
[HTML Server-Sent Events specification](https://html.spec.whatwg.org/multipage/server-sent-events.html)
with some Go-specific behavior.

Both the client, which reads the stream, and the server, which writes it, are
generated. The same event shapes are used for both sides.

### Event shapes

There is no [official standard for representing `text/event-stream` in OpenAPI](https://github.com/OAI/OpenAPI-Specification/discussions/4171)
before OAS 3.2. Because of this, ogen supports multiple ways of representing SSE
in schema. In ogen, this is called an SSE event shape.

An SSE event may contain the standard `id`, `event`, `data`, and `retry` fields.
The generated client dispatches an event only when at least one `data:` line is
present. If the `event` field is omitted, it defaults to `"message"` as defined
by the SSE specification.

You can represent SSE events in OpenAPI with multiple shapes. The shape is
selected with `x-ogen-sse-event-shape`.

#### data-only

By default, `text/event-stream` uses the `data-only` shape:

```yaml
text/event-stream:
  schema:
    type: object
    properties:
      message:
        type: string
      createdAt:
        type: string
        format: date-time
```

This shape describes only the SSE `data` field. Standard SSE fields are still
parsed by the client and exposed on the generated event type.

#### full

`full` shape describes the full SSE event envelope. This is useful when you need
discriminators on the `event` field or schema validation for the full envelope.

```yaml
text/event-stream:
  x-ogen-sse-event-shape: full
  schema:
    oneOf:
      - $ref: "#/components/schemas/EventA"
      - $ref: "#/components/schemas/EventB"
    discriminator:
      propertyName: event
      mapping:
        event_a: "#/components/schemas/EventA"
        event_b: "#/components/schemas/EventB"

# ...

EventA:
  type: object
  required: [ event, data ]
  properties:
    event:
      type: string
      enum: [ event_a ]
    data:
      $ref: "#/components/schemas/EventAData"
EventB:
  type: object
  required: [ event, data ]
  properties:
    event:
      type: string
      enum: [ event_b ]
    data:
      $ref: "#/components/schemas/EventBData"
```

In `full` mode the schema describes the full SSE event envelope.

It is not required to specify every standard field in the schema. Omitted
standard fields continue to follow default SSE event semantics.

#### full-array

`full-array` is the array form of `full` shape. The schema must be an array of
full SSE event envelopes.

#### Generated client

Generated SSE clients handle reconnection automatically. Reconnect behavior can
be configured with generated SSE client options, including the initial
`Last-Event-ID`, retry delay, maximum reconnect attempts, decoder buffer size,
maximum event size, and a retry error handler.

The stream-level last event ID and retry interval are updated automatically as
valid `id:` and `retry:` fields are parsed, even if the event is not
dispatched.

If the configured maximum event size is set and reached while parsing an event,
the client returns `ErrEventTooLarge` and drains the remaining part of that event
before continuing with the next one, without closing the stream.

Generated SSE responses comply with this interface:

```go
type Client[E any] interface {
    Next(ctx context.Context) (E, error)         // Returns the next event.
    All(ctx context.Context) iter.Seq2[E, error] // Exposes iterator over events.
    State() (state sse.State, latestErr error)   // Reports current stream state with the latest or terminal error.
    Close() error                                // Closes the stream.
}
```

#### Generated server

The generated SSE response type has an `Events` field, which is called by the
server after the response headers are sent, and writes the stream until it
returns. A nil `Events` sends an empty stream.

```go
func (h *Handler) GetEvents(ctx context.Context) (*api.GetEventsOK, error) {
    return &api.GetEventsOK{
        Events: func(ctx context.Context, s api.GetEventsOKSender) error {
            for message := range h.messages(ctx) {
                event := api.GetEventsOKEvent{
                    ID:   message.ID,
                    Data: api.Message{Text: message.Text},
                }
                if err := s.Send(ctx, event); err != nil {
                    return err
                }
            }
            return nil
        },
    }, nil
}
```

The sender complies with this interface:

```go
type Sender[E any] interface {
    Send(ctx context.Context, event E) error       // Encodes, writes and flushes the event.
    Comment(ctx context.Context, text string) error // Writes a comment, e.g. to keep the stream alive.
}
```

Every event is flushed, so it is delivered without waiting for the buffer to
fill. The passed context is the request context, so it is canceled when the
client disconnects. Returning an error from `Events` ends the stream: the
response is already sent, so the error is only reported to the server error
handler.

Event `data` is encoded as JSON, except for string schemas, which are sent
as-is, so that the stream is consumable by clients that expect plain text, like
the `EventSource` API.
## Serving the OpenAPI document and Swagger UI

ogen can embed the OpenAPI document into the generated package and serve it,
together with [Swagger UI](https://github.com/swagger-api/swagger-ui), from the
generated server. Enable the `server/swagger_ui` feature (it implies `server/spec`)
in the config file:

```yaml
generator:
  features:
    enable:
      - server/swagger_ui
```

Then mount the documentation with the `WithDocs` server option:

```go
srv, err := api.NewServer(handler, api.WithDocs("/docs"))
if err != nil {
	// ...
}
http.ListenAndServe(":8080", srv)
```

The server now serves:

| Path                  | Content                            |
|-----------------------|------------------------------------|
| `/docs/`              | Swagger UI                         |
| `/docs/openapi.json`  | OpenAPI document encoded as JSON   |
| `/docs/openapi.yaml`  | OpenAPI document encoded as YAML   |

The prefix is relative to the one set by `WithPathPrefix`. Documentation paths are
matched before API routes and bypass `Middleware`. Since Swagger UI is served from
the same origin as the API, no CORS configuration is required.

The generated package also exposes the document and standalone handlers, so they
can be mounted into any router:

```go
api.SpecJSON() // []byte
api.SpecYAML() // []byte

mux := http.NewServeMux()
mux.Handle("/docs/", http.StripPrefix("/docs", api.SwaggerUIHandler(
	api.WithDocsTitle("Petstore API"),
)))
```

Swagger UI static files are embedded into the binary by the
`github.com/ogen-go/ogen/swaggerui` package, which depends on the standard library
only. To load them from a CDN instead, use `WithDocsAssetsURL`:

```go
api.WithDocs("/docs", api.WithDocsAssetsURL("https://unpkg.com/swagger-ui-dist@5/"))
```

Enable only `server/spec` to embed the document and generate `SpecHandler` without
Swagger UI. In this case the generated code does not import any additional packages.

By default, the original document is embedded as is, so examples, descriptions and
specification extensions are preserved. If the document references external files
(`allow_remote` is enabled and `$ref` points outside the document), the expanded
self-contained document is embedded instead. This can be controlled with the
`spec_source` option: `auto` (default), `raw` or `expanded`.

# Links

- [Getting started](https://ogen.dev/docs/intro)
- [Sample project](https://github.com/ogen-go/example)
- [Security policy](https://github.com/ogen-go/ogen/blob/-/SECURITY.md)
- [Telegram chat `@ogen_dev`](https://t.me/ogen_dev)
