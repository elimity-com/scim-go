package patch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/supabase-community/scim-go/pkg/core"
	"github.com/supabase-community/scim-go/pkg/patch"
	"github.com/supabase-community/scim-go/pkg/scimerrors"
)

func TestApplyCreateFilteredValues(t *testing.T) {
	schemas := []*core.Schema{(&core.Schema{ID: core.SchemaUser, Name: "User"}).With(core.UserAttributes()...)}
	work := map[string]any{"type": "work", "value": "+3221234567"}
	for _, test := range []struct {
		name      string
		item      core.Object
		operation patch.Operation
		want      []any
	}{
		{
			name:      "add without values",
			item:      core.Object{},
			operation: operation(patch.OpAdd, `phoneNumbers[type eq "mobile"].value`, `"+32467420420"`),
			want:      []any{map[string]any{"type": "mobile", "value": "+32467420420"}},
		},
		{
			name:      "replace without a matching value",
			item:      core.Object{"phoneNumbers": []any{work}},
			operation: operation(patch.OpReplace, `phoneNumbers[type eq "mobile"].value`, `"+32467420420"`),
			want:      []any{work, map[string]any{"type": "mobile", "value": "+32467420420"}},
		},
		{
			name:      "replace a matching value",
			item:      core.Object{"phoneNumbers": []any{map[string]any{"type": "mobile", "value": "+32400000000"}}},
			operation: operation(patch.OpReplace, `phoneNumbers[type eq "mobile"].value`, `"+32467420420"`),
			want:      []any{map[string]any{"type": "mobile", "value": "+32467420420"}},
		},
		{
			name:      "filter joined by and",
			item:      core.Object{},
			operation: operation(patch.OpReplace, `phoneNumbers[Type eq "work" and primary eq true].value`, `"+32467420420"`),
			want:      []any{map[string]any{"type": "work", "primary": true, "value": "+32467420420"}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.NoError(t, patch.Apply(test.item, []patch.Operation{test.operation}, schemas, patch.CreateFilteredValues()))

			assert.Equal(t, test.want, test.item["phoneNumbers"])
		})
	}
}

func TestApplyCreateFilteredValuesKeepsNoTarget(t *testing.T) {
	schemas := []*core.Schema{(&core.Schema{ID: core.SchemaUser, Name: "User"}).With(core.UserAttributes()...)}
	for name, test := range map[string]struct {
		operation patch.Operation
		options   []patch.Option
	}{
		"without the option": {operation(patch.OpReplace, `phoneNumbers[type eq "mobile"].value`, `"+32467420420"`), nil},
		"co":                 {operation(patch.OpReplace, `phoneNumbers[type co "mob"].value`, `"+32467420420"`), []patch.Option{patch.CreateFilteredValues()}},
		"or":                 {operation(patch.OpReplace, `phoneNumbers[type eq "mobile" or type eq "home"].value`, `"+32467420420"`), []patch.Option{patch.CreateFilteredValues()}},
		"not":                {operation(patch.OpReplace, `phoneNumbers[not (type eq "work")].value`, `"+32467420420"`), []patch.Option{patch.CreateFilteredValues()}},
	} {
		t.Run(name, func(t *testing.T) {
			item := core.Object{"phoneNumbers": []any{map[string]any{"type": "work", "value": "+3221234567"}}}

			err := patch.Apply(item, []patch.Operation{test.operation}, schemas, test.options...)

			require.ErrorIs(t, err, scimerrors.ErrNoTarget(""))
			assert.Len(t, item["phoneNumbers"], 1)
		})
	}
}

func TestApplyCreateFilteredValuesDoesNotCreateOnRemove(t *testing.T) {
	schemas := []*core.Schema{(&core.Schema{ID: core.SchemaUser, Name: "User"}).With(core.UserAttributes()...)}
	item := core.Object{"phoneNumbers": []any{map[string]any{"type": "work", "value": "+3221234567"}}}

	require.NoError(t, patch.Apply(item, []patch.Operation{operation(patch.OpRemove, `phoneNumbers[type eq "mobile"].value`, "")}, schemas, patch.CreateFilteredValues()))

	assert.Equal(t, []any{map[string]any{"type": "work", "value": "+3221234567"}}, item["phoneNumbers"])
}
