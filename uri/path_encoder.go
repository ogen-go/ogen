package uri

import (
	"fmt"
	"net/url"
	"strings"
)

type PathStyle string

const (
	PathStyleSimple PathStyle = "simple"
	PathStyleLabel  PathStyle = "label"
	PathStyleMatrix PathStyle = "matrix"
)

func (s PathStyle) String() string { return string(s) }

type PathEncoder struct {
	param   string    // immutable
	style   PathStyle // immutable
	explode bool      // immutable
	*receiver
}

type PathEncoderConfig struct {
	Param   string
	Style   PathStyle
	Explode bool
}

func NewPathEncoder(cfg PathEncoderConfig) *PathEncoder {
	return &PathEncoder{
		receiver: newReceiver(),
		param:    url.PathEscape(cfg.Param),
		style:    cfg.Style,
		explode:  cfg.Explode,
	}
}

func (e *PathEncoder) checkParam() error {
	switch e.style {
	case PathStyleMatrix:
		return checkNotContains(e.param, "=")
	default:
		return nil
	}
}

func (e *PathEncoder) Result() (r string, _ error) {
	if err := e.checkParam(); err != nil {
		return "", err
	}
	switch e.typ {
	case typeNotSet:
		panic("encoder was not called, no value")
	case typeValue:
		e.val = url.PathEscape(e.val)
		return e.value()
	case typeArray:
		chars := ","
		switch e.style {
		case PathStyleLabel:
			if e.explode {
				chars = "."
			}
		case PathStyleMatrix:
			if e.explode {
				chars = ";"
			}
		}

		for i, val := range e.items {
			if err := checkNotContains(val, chars); err != nil {
				return "", err
			}
			e.items[i] = url.PathEscape(val)
		}
		return e.array()
	case typeObject:
		return e.object()
	default:
		panic(fmt.Sprintf("unexpected value type: %T", e.typ))
	}
}

func (e *PathEncoder) value() (string, error) {
	switch e.style {
	case PathStyleSimple:
		return e.val, nil
	case PathStyleLabel:
		return "." + e.val, nil
	case PathStyleMatrix:
		return ";" + e.param + "=" + e.val, nil
	default:
		panic("unreachable")
	}
}

func (e *PathEncoder) array() (string, error) {
	switch e.style {
	case PathStyleSimple:
		return strings.Join(e.items, ","), nil
	case PathStyleLabel:
		if !e.explode {
			return "." + strings.Join(e.items, ","), nil
		}
		return "." + strings.Join(e.items, "."), nil
	case PathStyleMatrix:
		if !e.explode {
			return ";" + e.param + "=" + strings.Join(e.items, ","), nil
		}
		prefix := ";" + e.param + "="
		return prefix + strings.Join(e.items, prefix), nil
	default:
		panic("unreachable")
	}
}

func (e *PathEncoder) object() (string, error) {
	kvSep, fieldSep := ",", ","
	if e.explode {
		kvSep = "="
		switch e.style {
		case PathStyleLabel:
			fieldSep = "."
		case PathStyleMatrix:
			fieldSep = ";"
		}
	}
	for i, f := range e.fields {
		if err := checkNotContains(f.Name, kvSep); err != nil {
			return "", err
		}
		if err := checkNotContains(f.Value, fieldSep); err != nil {
			return "", err
		}
		e.fields[i] = Field{
			Name:  url.PathEscape(f.Name),
			Value: url.PathEscape(f.Value),
		}
	}

	obj := encodeObject(kvSep[0], fieldSep[0], e.fields)
	switch e.style {
	case PathStyleSimple:
		return obj, nil
	case PathStyleLabel:
		return "." + obj, nil
	case PathStyleMatrix:
		if !e.explode {
			return ";" + e.param + "=" + obj, nil
		}
		return ";" + obj, nil
	default:
		panic("unreachable")
	}
}
