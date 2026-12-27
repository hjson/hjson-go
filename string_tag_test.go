package hjson

import (
	"encoding/json"
	"reflect"
	"testing"
)

type stringTagID int64

type stringTagEmbedded struct {
	Count int `json:"count,string"`
}

type stringTagStruct struct {
	stringTagEmbedded
	ID      stringTagID `json:"id,string"`
	OK      bool        `json:"ok,string"`
	Ratio   float64     `json:"ratio,omitempty,string"`
	Size    uint32      `json:"size,string"`
	Name    string      `json:"name,string"`
	Number  json.Number `json:"number,string"`
	Pointer *int        `json:"pointer,string"`
	Nil     *int        `json:"nil,string"`
	Skipped int         `json:"skipped,omitempty,string"`
	List    []int       `json:"list,string"`
}

func TestMarshalStringTagOption(t *testing.T) {
	n := 7
	in := stringTagStruct{
		stringTagEmbedded: stringTagEmbedded{Count: 3},
		ID:                9007199254740993,
		OK:                true,
		Ratio:             1.5,
		Size:              12,
		Name:              `say "hi"`,
		Number:            "42",
		Pointer:           &n,
		List:              []int{1},
	}

	// The quotes are needed also when other ambiguous strings are not quoted.
	unambiguous := DefaultOptions()
	unambiguous.QuoteAmbiguousStrings = false

	for _, options := range []EncoderOptions{DefaultOptions(), unambiguous} {
		testStringTagRoundTrip(t, in, options)
	}
}

func testStringTagRoundTrip(t *testing.T, in stringTagStruct, options EncoderOptions) {
	t.Helper()
	out, err := MarshalWithOptions(in, options)
	if err != nil {
		t.Fatal(err)
	}

	var back stringTagStruct
	if err := Unmarshal(out, &back); err != nil {
		t.Fatalf("Unmarshal of own output: %v\n%s", err, out)
	}
	if !reflect.DeepEqual(in, back) {
		t.Errorf("got %+v, want %+v\n%s", back, in, out)
	}

	// The same values are written as by encoding/json.
	fromJSON, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var want, got map[string]interface{}
	if err := json.Unmarshal(fromJSON, &want); err != nil {
		t.Fatal(err)
	}
	if err := Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("got %#v, want %#v\n%s", got, want, out)
	}
}
