package component

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestHTTPErrorPreservesNonOAuthAncestry(t *testing.T) {
	rejection := &HTTPError{Component: "private configuration identity", StatusCode: http.StatusForbidden}
	err := fmt.Errorf("discovery: %w", errors.Join(errors.New("other failure"), rejection))
	var got *HTTPError
	if !errors.As(err, &got) || got != rejection {
		t.Fatal("wrapped and joined rejection lost typed ancestry")
	}
	if len(AuthorizationErrors(err)) != 0 {
		t.Fatal("plain rejection became an OAuth challenge")
	}
	if rejection.Error() != "component HTTP request failed: 403" {
		t.Fatal("error text must contain only the controlled status")
	}
}
