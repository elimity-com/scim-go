package patch

import (
	"maps"
	"strings"

	"github.com/supabase-community/scim-go/pkg/core"
	"github.com/supabase-community/scim-go/pkg/filter"
)

// seed returns the value that a value filter describes, if the filter only compares sub-attributes of parent with "eq",
// joined by "and".
func seed(parent *core.Attribute, node *filter.Node) (core.Object, bool) {
	switch {
	case node == nil || node.Not() || node.HasPath():
		return nil, false
	case strings.EqualFold(node.Operator(), string(filter.OpAnd)):
		left, ok := seed(parent, node.Left())
		if !ok {
			return nil, false
		}
		right, ok := seed(parent, node.Right())
		if !ok {
			return nil, false
		}
		maps.Copy(left, right)
		return left, true
	case !strings.EqualFold(node.Operator(), string(filter.OpEquals)):
		return nil, false
	}
	path := node.AttrPath()
	if path.URI != "" || path.SubAttribute != "" {
		return nil, false
	}
	name := path.Name
	if parent != permissiveAttr {
		sub := parent.SubAttribute(name)
		if sub == nil {
			return nil, false
		}
		name = sub.Name
	}
	return core.Object{name: node.Value()}, true
}
