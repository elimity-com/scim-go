// Package patch applies SCIM PATCH operations to resources, per RFC 7644 Section 3.5.2.
package patch

import (
	"github.com/supabase-community/scim-go/pkg/core"
)

// Apply applies the operations to resource in place; RFC 7644 Section 3.5.2 atomicity is left to the caller.
func Apply(resource core.Object, ops []Operation, schemas core.Schemas, opts ...Option) error {
	o := options{budget: budget{maxOutputBytes: DefaultMaxWriteBytes}}
	for _, opt := range opts {
		opt(&o)
	}
	p := &patcher{schemas: schemas, budget: &o.budget, indexes: indexCache{}, acceptStringBooleans: o.acceptStringBooleans, acceptStringValues: o.acceptStringValues, createFilteredValues: o.createFilteredValues}
	return p.run(resource, ops)
}
