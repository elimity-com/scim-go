package patch

// Option configures how Apply applies operations.
type Option func(*options)

type options struct {
	budget               budget
	acceptStringBooleans bool
	createFilteredValues bool
}

// MaxFilterEvaluations caps the value filter clause checks of one request; costlier requests are refused, and zero lifts the cap.
func MaxFilterEvaluations(n int) Option {
	return func(o *options) { o.budget.max = n }
}

// MaxWriteBytes caps the bytes one request's add and replace operations may write; costlier requests are refused, and zero lifts the cap.
func MaxWriteBytes(n int) Option {
	return func(o *options) { o.budget.maxOutputBytes = n }
}

// AcceptStringBooleans lets operations set a boolean attribute to "true" or "false", in any case, as Microsoft Entra ID
// sends them unless its SCIM compliance flag aadOptscim062020 is set, and always in its provisioning on demand; RFC 7643
// requires a JSON boolean.
func AcceptStringBooleans() Option {
	return func(o *options) { o.acceptStringBooleans = true }
}

// CreateFilteredValues lets add and replace operations whose path filters a multi-valued attribute create the value the
// filter describes when no value matches it, as Microsoft Entra ID expects when it sets a new phone number or address.
// It only applies to a filter that compares sub-attributes with "eq", joined by "and"; RFC 7644, Section 3.5.2.3
// requires such a replace to fail with "noTarget".
func CreateFilteredValues() Option {
	return func(o *options) { o.createFilteredValues = true }
}
