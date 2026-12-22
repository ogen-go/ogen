package http

import (
	"strings"

	"github.com/go-faster/errors"

	"github.com/ogen-go/ogen/uri"
)

// AcceptHeader represents the content of an HTTP Accept Header.
//
// Supports multiple media ranges (comma separated), wildcards and media type
// parameters, e.g. "application/vnd.api+json;version=2".
//
// Does NOT support q-factor weighting: the weight and any parameters after
// it are stripped and ignored.
type AcceptHeader []string

// AcceptHeaderNew creates a new accept header from the given media types.
// Expects each passed string to be a single media type, e.g. application/json
// or a wildcard of acceptable formats, e.g. application/*.
func AcceptHeaderNew(mediaType ...string) AcceptHeader {
	return AcceptHeader(mediaType)
}

// MarshalText implements encoding.TextMarshaler.
func (s AcceptHeader) MarshalText() ([]byte, error) {
	return []byte(strings.Join(s, ", ")), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (s *AcceptHeader) UnmarshalText(data []byte) error {
	*s = parseAcceptHeader(string(data))
	return nil
}

func parseAcceptHeader(data string) AcceptHeader {
	var result AcceptHeader
	for segment := range strings.SplitSeq(data, ",") {
		if mediaRange := parseMediaRange(segment); mediaRange != "" {
			if result == nil {
				// Bound the hint for headers with many empty segments.
				result = make(AcceptHeader, 0, min(1+strings.Count(data, ","), 8))
			}
			result = append(result, mediaRange)
		}
	}
	return result
}

// parseMediaRange normalizes a single media range of the Accept header.
//
// The type and subtype are lowercased, whitespace around parameters is
// removed. The q-factor weight and accept extensions after it are dropped.
func parseMediaRange(segment string) string {
	typ, params, _ := strings.Cut(segment, ";")
	typ = strings.ToLower(strings.TrimSpace(typ))
	if typ == "" || params == "" {
		return typ
	}

	var b strings.Builder
	b.WriteString(typ)
	for param := range strings.SplitSeq(params, ";") {
		param = strings.TrimSpace(param)
		if param == "" {
			continue
		}
		key, value, _ := strings.Cut(param, "=")
		key = strings.TrimSpace(key)
		if strings.EqualFold(key, "q") {
			// Weight separates media type parameters from accept extensions.
			break
		}
		b.WriteByte(';')
		b.WriteString(strings.ToLower(key))
		b.WriteByte('=')
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}

// MatchesContentType returns true if the given content type is
// matching at least one of the media ranges in the accept header.
//
// Empty header matches any content type, since a request without the Accept
// header means that the client accepts any media type.
//
// Media range without parameters matches content type with any parameters.
// Media range with parameters matches only content type with the same
// parameters.
func (s AcceptHeader) MatchesContentType(contentType string) bool {
	if len(s) == 0 {
		return true
	}

	ctType, ctParams, _ := strings.Cut(parseMediaRange(contentType), ";")
	for _, pattern := range s {
		typ, params, hasParams := strings.Cut(parseMediaRange(pattern), ";")
		if !MatchContentType(typ, ctType) {
			continue
		}
		if !hasParams || params == ctParams {
			return true
		}
	}
	return false
}

// DecodeURI decodes AcceptHeader from HTTP Headers.
func (s *AcceptHeader) DecodeURI(d uri.Decoder) error {
	val, err := d.DecodeValue()
	if err != nil {
		return errors.Wrap(err, "decode accept header")
	}
	*s = parseAcceptHeader(val)
	return nil
}

// EncodeURI encodes AcceptHeader as HTTP Headers.
//
// Empty header is not sent.
func (s *AcceptHeader) EncodeURI(e uri.Encoder) error {
	if len(*s) == 0 {
		return nil
	}
	if err := e.EncodeValue(strings.Join(*s, ", ")); err != nil {
		return errors.Wrap(err, "encode accept header")
	}
	return nil
}
