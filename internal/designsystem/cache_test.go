package designsystem

import (
	"net/http"
	"testing"
)

func TestCatalogueCacheDirectives(t *testing.T) {
	for _, test := range []struct {
		headers []string
		want    bool
	}{
		{[]string{"public, no-transform, max-age=0, must-revalidate"}, true},
		{[]string{"PUBLIC", "No-Transform"}, true},
		{nil, false}, {[]string{"public"}, false}, {[]string{"no-transform"}, false},
		{[]string{"public, x-no-transform"}, false}, {[]string{"public, no-transform, private"}, false},
		{[]string{`public, extension="a,no-transform,b"`}, false},
	} {
		if protectsHTML(http.Header{"Cache-Control": test.headers}) != test.want {
			t.Errorf("unexpected result for %q", test.headers)
		}
	}
}
