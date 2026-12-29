package hjson

import (
	"reflect"
	"testing"
)

func TestJSONTokensForStringDestinations(t *testing.T) {
	type dest struct {
		Port string
		Name string
	}

	for input, expected := range map[string]dest{
		`{"port":5,"name":"x"}`:         {"5", "x"},
		"{\"port\":5,\"name\":\"x\"\n}": {"5", "x"},
		`{"port":true,"name":null}`:     {"true", "null"},
	} {
		var got dest
		if err := Unmarshal([]byte(input), &got); err != nil {
			t.Errorf("%s: %v", input, err)
		} else if got != expected {
			t.Errorf("%s: got %#v, expected %#v", input, got, expected)
		}
	}

	var list []string
	if err := Unmarshal([]byte(`[1,true,false,null,1.20e+02]`), &list); err != nil {
		t.Error(err)
	} else if !reflect.DeepEqual(list, []string{"1", "true", "false", "null", "1.20e+02"}) {
		t.Errorf("got %#v", list)
	}

	var text struct{ A, B textValue }
	if err := Unmarshal([]byte(`{"a":5,"b":true}`), &text); err != nil {
		t.Error(err)
	} else if text.A.text != "5" || text.B.text != "true" {
		t.Errorf("got %#v", text)
	}
}

func TestHjsonQuotelessStringDestinations(t *testing.T) {
	for input, expected := range map[string]string{
		"msg: 5, 6 items":          "5, 6 items",
		"msg: 8080 # http port":    "8080 # http port",
		"{\"msg\": 5, 6 items\n}":  "5, 6 items",
		"msg: null // unset":       "null // unset",
		"msg: false /* comment */": "false /* comment */",
		"msg: foo # bar, {baz}":    "foo # bar, {baz}",
		"msg: 5 apples, 6 figs":    "5 apples, 6 figs",
	} {
		var got struct{ Msg string }
		if err := Unmarshal([]byte(input), &got); err != nil {
			t.Errorf("%q: %v", input, err)
		} else if got.Msg != expected {
			t.Errorf("%q: got %q, want %q", input, got.Msg, expected)
		}
	}

	var got struct{ Msg textValue }
	if err := Unmarshal([]byte("msg: 5, 6 items"), &got); err != nil {
		t.Fatal(err)
	}
	if got.Msg.text != "5, 6 items" {
		t.Errorf("text destination: got %q, want %q", got.Msg.text, "5, 6 items")
	}
}

type textValue struct{ text string }

func (v *textValue) UnmarshalText(data []byte) error {
	v.text = string(data)
	return nil
}
