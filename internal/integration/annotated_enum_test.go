package integration

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_annotated_enum"
)

type annotatedEnumHandler struct {
	params api.CreatePetParams
}

func (h *annotatedEnumHandler) CreatePet(_ context.Context, req *api.Pet, params api.CreatePetParams) (*api.Pet, error) {
	h.params = params
	return req, nil
}

func TestAnnotatedEnum(t *testing.T) {
	ctx := context.Background()

	h := &annotatedEnumHandler{}
	srv, err := api.NewServer(h)
	require.NoError(t, err)
	s := httptest.NewServer(srv)
	defer s.Close()

	client, err := api.NewClient(s.URL, api.WithClient(s.Client()))
	require.NoError(t, err)

	var nullStatus api.NilPetStatus
	nullStatus.SetToNull()
	pet := &api.Pet{
		Type:         api.PetTypeGuineaPig,
		Size:         api.NewNilPetSize(api.PetSizeSmall),
		Status:       nullStatus,
		Weight:       api.NewOptPetWeight(api.PetWeight25),
		Tag:          api.NewOptPetTag(api.NewPetTag1PetTag(api.PetTag1Shy)),
		PreviousType: api.NewOptPetType(api.PetTypeDog),
	}

	t.Run("RoundTrip", func(t *testing.T) {
		a := require.New(t)
		params := api.CreatePetParams{
			Sort:     api.NewOptSortOrder(api.SortOrderDesc),
			Priority: api.Priority2,
		}
		resp, err := client.CreatePet(ctx, pet, params)
		a.NoError(err)
		a.Equal(pet, resp)
		a.Equal(params, h.params)
	})
	t.Run("ParameterDefault", func(t *testing.T) {
		a := require.New(t)
		_, err := client.CreatePet(ctx, pet, api.CreatePetParams{Priority: api.Priority1})
		a.NoError(err)
		a.Equal(api.NewOptSortOrder(api.SortOrderAsc), h.params.Sort)
	})
	t.Run("UnknownValue", func(t *testing.T) {
		a := require.New(t)
		var got api.Pet
		a.NoError(got.Decode(jx.DecodeStr(`{"type":"parrot","size":null,"status":null}`)))
		a.ErrorContains(got.Validate(), "invalid value: parrot")
	})
}
