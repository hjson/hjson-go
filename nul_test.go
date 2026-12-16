package hjson

import "testing"

func TestTrailingAfterNUL(t *testing.T) {
	for _, s := range []string{"{\"a\":1}\x00junk", "[1]\x00 2", "{a:1}\x00}"} {
		var v interface{}
		if err := Unmarshal([]byte(s), &v); err == nil {
			t.Errorf("%q: accepted, value %v", s, v)
		}
	}
}
