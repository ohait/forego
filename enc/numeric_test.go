package enc_test

import (
	"math"
	"testing"

	"github.com/ohait/forego/ctx/log"
	"github.com/ohait/forego/enc"
	"github.com/ohait/forego/test"
)

func TestFloatInfinityJSON(t *testing.T) {
	c := test.Context(t)

	b, err := enc.Float(math.Inf(1)).MarshalJSON()
	test.NoError(t, err)
	test.EqualsStr(t, string(b), "1e999")

	b, err = enc.Float(math.Inf(-1)).MarshalJSON()
	test.NoError(t, err)
	test.EqualsStr(t, string(b), "-1e999")

	b, err = enc.Float(math.NaN()).MarshalJSON()
	test.NoError(t, err)
	test.EqualsStr(t, string(b), "null")

	b, err = enc.Float(1.5).MarshalJSON()
	test.NoError(t, err)
	test.EqualsStr(t, string(b), "1.5")

	// ±Inf survives a full encode/decode round trip
	type bounds struct {
		Min float64 `json:"min"`
		Max float64 `json:"max"`
	}
	src := bounds{Min: math.Inf(-1), Max: math.Inf(1)}
	json, err := enc.MarshalJSON(c, map[string]any{"min": enc.Float(src.Min), "max": enc.Float(src.Max)})
	test.NoError(t, err)
	log.Debugf(c, "%s", json)
	test.EqualsStr(t, string(json), `{"max":1e999,"min":-1e999}`)

	var out bounds
	test.NoError(t, enc.UnmarshalJSON(c, json, &out))
	test.EqualsGo(t, math.Inf(-1), out.Min)
	test.EqualsGo(t, math.Inf(1), out.Max)

	// out of range numbers in json read as infinity
	var f float64
	test.NoError(t, enc.UnmarshalJSON(c, []byte("1e999"), &f))
	test.EqualsGo(t, math.Inf(1), f)

	v, err := enc.Digits("1e999").Float64()
	test.NoError(t, err)
	test.EqualsGo(t, math.Inf(1), v)
}
