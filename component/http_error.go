package component

import (
	"fmt"
)

// HTTPError reports a non-OAuth rejection from an HTTP component. Component is
// configuration identity, not proof of which credential or policy caused denial.
// Response bodies, headers and destination URLs are deliberately not retained.
type HTTPError struct {
	Component  string
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("component HTTP request failed: %d", e.StatusCode)
}
