package ir

import (
	"fmt"
	"mime"
	"strconv"
	"strings"

	"github.com/ogen-go/ogen/internal/xmaps"
	"github.com/ogen-go/ogen/openapi"
)

// ContentType is a Content-Type header value.
type ContentType string

func (t ContentType) Mask() bool { return strings.ContainsRune(string(t), '*') }

func (t ContentType) String() string { return string(t) }

// HasParams whether content type has parameters, like "application/json; version=2".
//
// Content type keeps parameters only if they are needed to distinguish it from
// other content types of the same request or response.
func (t ContentType) HasParams() bool { return strings.ContainsRune(string(t), ';') }

// split returns media type and parameters of content type.
func (t ContentType) split() (base string, params map[string]string) {
	base, params, err := mime.ParseMediaType(string(t))
	if err != nil {
		// Content type is validated by the parser.
		panic(fmt.Sprintf("invalid content type %q: %v", t, err))
	}
	return base, params
}

// ContentsHaveParams whether any content type of contents has parameters.
func ContentsHaveParams(contents map[ContentType]Media) bool {
	for ct := range contents {
		if ct.HasParams() {
			return true
		}
	}
	return false
}

// MatchContentTypeExpr returns Go expression that matches parsed media type
// variable ctVar and parameters variable paramsVar against content type t.
//
// Parameters are compared only if t has the same media type as other
// content types of contents. Every parameter used by such content types is
// compared, so the order of checks does not matter.
func MatchContentTypeExpr(ctVar, paramsVar string, t ContentType, contents map[ContentType]Media) string {
	if t.Mask() {
		return fmt.Sprintf("ht.MatchContentType(%q, %s)", string(t), ctVar)
	}
	if !ContentsHaveParams(contents) {
		return fmt.Sprintf("%s == %q", ctVar, string(t))
	}

	base, params := t.split()
	names := map[string]struct{}{}
	for other := range contents {
		if other.Mask() {
			continue
		}
		otherBase, otherParams := other.split()
		if otherBase != base {
			continue
		}
		for name := range otherParams {
			names[name] = struct{}{}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s == %q", ctVar, base)
	for _, name := range xmaps.SortedKeys(names) {
		fmt.Fprintf(&b, " && %s[%s] == %s", paramsVar, strconv.Quote(name), strconv.Quote(params[name]))
	}
	return b.String()
}

// Encoding of body.
type Encoding string

const (
	// EncodingJSON is Encoding for json.
	EncodingJSON Encoding = "application/json"
	// EncodingProblemJSON is Encoding for RFC 7807 problem details.
	EncodingProblemJSON Encoding = "application/problem+json"
	// EncodingFormURLEncoded is Encoding for URL-encoded form.
	EncodingFormURLEncoded Encoding = "application/x-www-form-urlencoded"
	// EncodingMultipart is Encoding for multipart form.
	EncodingMultipart Encoding = "multipart/form-data"
	// EncodingOctetStream is Encoding for binary.
	EncodingOctetStream Encoding = "application/octet-stream"
	// EncodingTextPlain is Encoding for text.
	EncodingTextPlain Encoding = "text/plain"
	// EncodingEventStream is Encoding for Server-Sent Events.
	EncodingEventStream Encoding = "text/event-stream"
)

func (t Encoding) String() string { return string(t) }

func (t Encoding) JSON() bool { return t == EncodingJSON }

func (t Encoding) ProblemJSON() bool { return t == EncodingProblemJSON }

func (t Encoding) FormURLEncoded() bool { return t == EncodingFormURLEncoded }

func (t Encoding) MultipartForm() bool { return t == EncodingMultipart }

func (t Encoding) OctetStream() bool { return t == EncodingOctetStream }

func (t Encoding) TextPlain() bool { return t == EncodingTextPlain }

func (t Encoding) EventStream() bool { return t == EncodingEventStream }

type Media struct {
	// Encoding is the parsed content type used for encoding, but not for header value.
	Encoding Encoding
	// Type is response or request type.
	Type *Type

	// JSONStreaming indicates that the JSON media should be streamed.
	JSONStreaming bool
	// RawResponse indicates that the raw HTTP response should be returned.
	RawResponse bool
	// SSEEventShape specifies the Server-Sent Events encoding mode for this media.
	SSEEventShape openapi.SSEEventShape
}
