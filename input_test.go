package hmc_test

import (
	"bytes"
	"encoding/gob"
	"regexp"
	"testing"

	"github.com/Teajey/hmc"
	"github.com/Teajey/hmc/internal/assert"
)

// so that these snapshots are not affected by other formatting changes
type formatted struct {
	Label     string `json:"-"`
	Type      string
	Name      string `json:"-"`
	Value     string
	Checked   bool `json:",omitempty"`
	Error     string
	Required  bool           `json:",omitempty"`
	Disabled  bool           `json:",omitempty"`
	MinLength uint           `json:",omitempty"`
	MaxLength uint           `json:",omitempty"`
	Step      float32        `json:",omitempty"`
	Min       string         `json:",omitempty"`
	Max       string         `json:",omitempty"`
	Pattern   *regexp.Regexp `json:",omitempty"`
}

func TestInputValidation(t *testing.T) {
	inputs := []hmc.Input{
		{
			Required: true,
		},
		{
			Min: "123",
		},
		{
			Type:  "number",
			Value: "123",
			Min:   "1000",
		},
		{
			Type:  "number",
			Max:   "123",
			Value: "1000",
		},
		{
			Type:      "number",
			MaxLength: 3,
			Value:     "1234",
		},
		{
			Type:      "number",
			MaxLength: 3,
			Value:     "123",
		},
		{
			Type:      "number",
			MinLength: 5,
			Value:     "1234",
		},
		{
			Type:      "number",
			MinLength: 5,
			Value:     "12345",
		},
		{
			Min:   "abc",
			Value: "def",
		},
		{
			Max:   "abc",
			Value: "def",
		},
		{
			Min:   "def",
			Value: "abc",
		},
		{
			Max:   "def",
			Value: "abc",
		},
		{
			Min:   "abc",
			Value: "abc",
		},
		{
			Max:   "abc",
			Value: "abc",
		},
	}
	formatInputs := make([]formatted, len(inputs))
	for i := range inputs {
		if err := inputs[i].Validate(); err != nil {
			inputs[i].Error = err.Error()
		}
		formatInputs[i] = formatted(inputs[i])
	}
	assert.SnapshotJson(t, formatInputs)
}

func TestInputInvalidDate(t *testing.T) {
	input := hmc.Input{
		Value: "abc",
	}
	val, err := input.ParseValueAsDate()
	if err != nil {
		input.Error = err.Error()
	}
	assert.True(t, "result is unset", val.IsZero())
	assert.SnapshotJson(t, formatted(input))
}

func TestInputInvalidTime(t *testing.T) {
	input := hmc.Input{
		Value: "abc",
	}
	val, err := input.ParseValueAsTime()
	if err != nil {
		input.Error = err.Error()
	}
	assert.True(t, "result is unset", val.IsZero())
	assert.SnapshotJson(t, formatted(input))
}

func TestInputInvalidDatetimeLocal(t *testing.T) {
	input := hmc.Input{
		Value: "abc",
	}
	val, err := input.ParseValueAsDatetimeLocal()
	if err != nil {
		input.Error = err.Error()
	}
	assert.True(t, "result is unset", val.IsZero())
	assert.SnapshotJson(t, formatted(input))
}

func TestInputGobPattern(t *testing.T) {
	in := hmc.Input{Name: "zip", Pattern: regexp.MustCompile(`^\d{5}$`)}

	var buf bytes.Buffer

	err := gob.NewEncoder(&buf).Encode(in)
	assert.FatalErr(t, "while encoding", err)

	var out hmc.Input

	err = gob.NewDecoder(&buf).Decode(&out)
	assert.FatalErr(t, "while decoding", err)

	assert.Eq(t, "pattern persists", out.Pattern.String(), in.Pattern.String())
}

func TestInputGobPatternNil(t *testing.T) {
	in := hmc.Input{Name: "zip", Pattern: nil}

	var buf bytes.Buffer

	err := gob.NewEncoder(&buf).Encode(in)
	assert.FatalErr(t, "while encoding", err)

	var out hmc.Input

	err = gob.NewDecoder(&buf).Decode(&out)
	assert.FatalErr(t, "while decoding", err)

	assert.Eq(t, "pattern stays nil", out.Pattern, in.Pattern)
}

func TestInputGobPatternEmpty(t *testing.T) {
	in := hmc.Input{Name: "zip", Pattern: regexp.MustCompile(``)}

	var buf bytes.Buffer

	err := gob.NewEncoder(&buf).Encode(in)
	assert.FatalErr(t, "while encoding", err)

	var out hmc.Input

	err = gob.NewDecoder(&buf).Decode(&out)
	assert.FatalErr(t, "while decoding", err)

	assert.Eq(t, "pattern is nil", out.Pattern, nil)
}
