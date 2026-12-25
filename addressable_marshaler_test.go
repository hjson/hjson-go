package hjson

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

type regionID int

func (r *regionID) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("region-%d", *r)), nil
}

func (r *regionID) UnmarshalText(b []byte) error {
	_, err := fmt.Sscanf(string(b), "region-%d", r)
	return err
}

func TestAddressableTextMarshaler(t *testing.T) {
	type config struct {
		Region regionID `json:"region"`
	}
	original := config{7}
	for _, tc := range []struct {
		name string
		v    interface{}
		dest interface{}
	}{
		{"pointer-to-struct", &original, &config{}},
		{"struct-slice", []config{original}, &[]config{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j, jerr := json.Marshal(tc.v)
			h, herr := Marshal(tc.v)
			rerr := Unmarshal(h, tc.dest)
			if jerr != nil || herr != nil || !strings.Contains(string(j), "region-7") || !strings.Contains(string(h), "region-7") || rerr != nil {
				t.Fatalf("json=%s %v; hjson=%s %v; round trip error=%v", j, jerr, h, herr, rerr)
			}
		})
	}
}

func TestAddressableBigFloatRoundTrip(t *testing.T) {
	type config struct {
		Amount big.Float `json:"amount"`
	}
	orig := config{*big.NewFloat(1.25)}
	j, jerr := json.Marshal(&orig)
	h, herr := Marshal(&orig)
	var decoded config
	rerr := Unmarshal(h, &decoded)
	if jerr != nil || herr != nil || rerr != nil || decoded.Amount.Cmp(&orig.Amount) != 0 {
		t.Fatalf("json=%s %v; hjson=%s %v; decoded=%s err=%v", j, jerr, h, herr, decoded.Amount.Text('g', -1), rerr)
	}
}

type addressableJSONPriority int

func (v addressableJSONPriority) MarshalText() ([]byte, error) {
	return []byte("from-text"), nil
}

func (v *addressableJSONPriority) MarshalJSON() ([]byte, error) {
	return []byte(`"from-json"`), nil
}

func TestAddressableJSONMarshalerTakesPriority(t *testing.T) {
	type config struct {
		Value addressableJSONPriority `json:"value"`
	}
	value := config{7}
	for _, tc := range []struct {
		name  string
		input interface{}
		want  string
	}{
		{"addressable field", &value, "from-json"},
		{"unaddressable field", value, "from-text"},
		{"slice element", []addressableJSONPriority{7}, "from-json"},
		{"map value", map[string]addressableJSONPriority{"value": 7}, "from-text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := Marshal(tc.input)
			if err != nil || !strings.Contains(string(h), tc.want) {
				t.Fatalf("Marshal(%#v) = %q, %v; want %s", tc.input, h, err, tc.want)
			}
		})
	}
}
