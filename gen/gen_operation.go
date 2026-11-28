package gen

import (
	"maps"
	"slices"
	"strings"

	"github.com/go-faster/errors"
	"go.uber.org/zap"

	"github.com/ogen-go/ogen/gen/ir"
	"github.com/ogen-go/ogen/internal/xslices"
	"github.com/ogen-go/ogen/jsonschema"
	"github.com/ogen-go/ogen/openapi"
)

func (g *Generator) generateOperation(ctx *genctx, webhookName string, spec *openapi.Operation) (_ *ir.Operation, err error) {
	var opName string
	switch {
	case spec.OperationID != "":
		opName, err = g.namer().pascalNonEmpty(spec.OperationID)
	case webhookName != "":
		opName, err = g.namer().pascalNonEmpty(webhookName, strings.ToLower(spec.HTTPMethod))
	default:
		opName, err = g.namer().pascal(spec.Path.String(), strings.ToLower(spec.HTTPMethod))
	}
	if err != nil {
		return nil, errors.Wrap(err, "operation name")
	}

	op := &ir.Operation{
		Name:        opName,
		Summary:     spec.Summary,
		Description: spec.Description,
		Deprecated:  spec.Deprecated,
		Spec:        spec,
	}

	if spec.XOgenOperationGroup != "" {
		op.OperationGroup, err = g.namer().pascalNonEmpty(spec.XOgenOperationGroup)
		if err != nil {
			return nil, errors.Wrap(err, "operation group")
		}
	}

	vetPathParametersUsed(g.log, op.Spec.Path, spec.Parameters)
	// Convert []openapi.Parameter to []*ir.Parameter.
	op.Params, err = g.generateParameters(ctx, op.Name, spec.Parameters)
	if err != nil {
		return nil, errors.Wrap(err, "parameters")
	}

	// Convert []openapi.PathPart to []*ir.PathPart
	op.PathParts = convertPathParts(op.Spec.Path, op.Params)

	if spec.RequestBody != nil {
		op.Request, err = g.generateRequest(ctx, op.Name, spec.RequestBody)
		if err != nil {
			return nil, errors.Wrap(err, "requestBody")
		}
	}

	op.Responses, err = g.generateResponses(ctx, op.Name, spec.Responses)
	if err != nil {
		return nil, errors.Wrap(err, "responses")
	}

	op.Security, err = g.generateSecurities(ctx, opName, spec.Security)
	if err != nil {
		return nil, errors.Wrap(err, "security")
	}

	if acceptParam := acceptHeaderParameter(op, spec); acceptParam != nil {
		op.Params = append(op.Params, acceptParam)
	}

	return op, nil
}

func vetPathParametersUsed(log *zap.Logger, parts openapi.Path, params []*openapi.Parameter) {
	used := map[string]struct{}{}
	for _, p := range parts {
		if !p.IsParam() || !p.Param.In.Path() {
			continue
		}
		used[p.Param.Name] = struct{}{}
	}

	for _, p := range params {
		if !p.In.Path() {
			continue
		}
		if _, ok := used[p.Name]; !ok {
			log.Warn("Path parameter is not used",
				zap.String("name", p.Name),
				zapPosition(p),
			)
		}
	}
}

func convertPathParts(parts openapi.Path, params []*ir.Parameter) []*ir.PathPart {
	find := func(pname string) (*ir.Parameter, bool) {
		return xslices.FindFunc(params, func(p *ir.Parameter) bool {
			return p.Spec.Name == pname && p.Spec.In.Path()
		})
	}

	result := make([]*ir.PathPart, 0, len(parts))
	for _, part := range parts {
		if !part.IsParam() {
			result = append(result, &ir.PathPart{Raw: part.Raw})
			continue
		}

		param, found := find(part.Param.Name)
		if !found {
			panic(unreachable(part.Param.Name))
		}

		result = append(result, &ir.PathPart{Param: param})
	}

	return result
}

// acceptHeaderParameter returns the auto-generated parameter for the Accept
// header, if some response of the operation has multiple content types.
//
// Returns nil if the parameter is not needed or can't be added.
func acceptHeaderParameter(op *ir.Operation, spec *openapi.Operation) *ir.Parameter {
	if op.HasRawResponse() {
		// No parameter parsing means no parameter structure is available.
		return nil
	}

	for _, p := range op.Params {
		// Accept header is already defined, or the name is taken by other parameter.
		if p.Name == "Accept" || (p.Spec.In.Header() && strings.EqualFold(p.Spec.Name, "Accept")) {
			return nil
		}
	}

	responses := slices.Collect(maps.Values(spec.Responses.StatusCode))
	responses = append(responses, spec.Responses.Pattern[:]...)
	responses = append(responses, spec.Responses.Default)
	if !slices.ContainsFunc(responses, func(r *openapi.Response) bool {
		return r != nil && len(r.Content) > 1
	}) {
		return nil
	}

	return &ir.Parameter{
		Name: "Accept",
		Type: &ir.Type{
			Doc:  "Auto-generated parameter for the Accept header",
			Kind: ir.KindStruct,
			Name: "ht.AcceptHeader",
		},
		Spec: &openapi.Parameter{
			Name:        "Accept",
			Description: "Auto-generated parameter for the Accept header",
			Schema: &jsonschema.Schema{
				Type: jsonschema.String,
			},
			In: openapi.LocationHeader,
		},
	}
}
