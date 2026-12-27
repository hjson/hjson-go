package hjson

import (
	"reflect"
	"testing"
)

// The destination type must not change where a number, boolean or null ends.
func TestTokensEndTheSameWayForStringDestinations(t *testing.T) {
	type dest struct {
		Port string
		Name string
	}

	for input, expected := range map[string]dest{
		`{"port":5,"name":"x"}`:                  {"5", "x"},
		`{port: true}`:                           {"true", ""},
		"port: 8080 # http port\nname: x":        {"8080", "x"},
		"port: null // unset\nname: false /* */": {"null", "false"},
		// a quoteless string still runs to the end of the line
		"name: foo # bar, {baz}": {"", "foo # bar, {baz}"},
		"name: 5 apples, 6 figs": {"", "5 apples, 6 figs"},
	} {
		var got dest
		if err := Unmarshal([]byte(input), &got); err != nil {
			t.Errorf("%s: %v", input, err)
		} else if got != expected {
			t.Errorf("%s: got %#v, expected %#v", input, got, expected)
		}
	}

	var list []string
	if err := Unmarshal([]byte(`[1,2]`), &list); err != nil {
		t.Error(err)
	} else if !reflect.DeepEqual(list, []string{"1", "2"}) {
		t.Errorf("got %#v", list)
	}

	var text struct{ A, B textValue }
	if err := Unmarshal([]byte(`{"a":5,"b":true}`), &text); err != nil {
		t.Error(err)
	} else if text.A.text != "5" || text.B.text != "true" {
		t.Errorf("got %#v", text)
	}
}

type textValue struct{ text string }

func (v *textValue) UnmarshalText(data []byte) error {
	v.text = string(data)
	return nil
}
