package main

import (
	"encoding/json"
	"testing"
)

func TestFixJSONKeepsEscapedBackslashes(t *testing.T) {
	for _, value := range []string{
		"<a> & <b>",
		"\b\f",
		`C:\u003cdir`,
		`\u003e \u0026 \u0008 \u000c`,
		`\\u003c`,
		"\\<",
	} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		fixed := fixJSON(data)

		var back string
		if err := json.Unmarshal(fixed, &back); err != nil {
			t.Errorf("%q: invalid JSON %s: %v", value, fixed, err)
		} else if back != value {
			t.Errorf("%q: read back as %q from %s", value, back, fixed)
		}
	}

	if got := string(fixJSON([]byte(`"\u003c\u003e\u0026\u0008\u000c\n"`))); got != `"<>&\b\f\n"` {
		t.Errorf("got %s", got)
	}
}
