package claude

import "testing"

func TestPlanAnswer(t *testing.T) {
	for name, c := range map[string]struct {
		printed, want string
		fails         bool
	}{
		"structured": {printed: `{"is_error":false,"result":"done","structured_output":{"a":1}}`, want: `{"a":1}`},
		"as text":    {printed: `{"is_error":false,"result":"{\"a\":1}"}`, want: `{"a":1}`},
		"null":       {printed: `{"result":"{}","structured_output":null}`, want: `{}`},
		"refused":    {printed: `{"is_error":true,"result":"Not logged in"}`, fails: true},
		"no json":    {printed: "command not found", fails: true},
	} {
		got, err := Adapter{}.PlanAnswer(c.printed)
		if (err != nil) != c.fails || string(got) != c.want {
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
}
