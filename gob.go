package hmc

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"regexp"
)

type inputGob struct {
	Label     string
	Type      string
	Name      string
	Value     string
	Checked   bool
	Error     string
	Required  bool
	Disabled  bool
	MinLength uint
	MaxLength uint
	Step      float32
	Min       string
	Max       string
	Pattern   []byte
}

func (i Input) GobEncode() ([]byte, error) {
	ig := inputGob{
		Label:     i.Label,
		Type:      i.Type,
		Name:      i.Name,
		Value:     i.Value,
		Checked:   i.Checked,
		Error:     i.Error,
		Required:  i.Required,
		Disabled:  i.Disabled,
		MinLength: i.MinLength,
		MaxLength: i.MaxLength,
		Step:      i.Step,
		Min:       i.Min,
		Max:       i.Max,
	}

	if i.Pattern != nil {
		patternText, err := i.Pattern.MarshalText()
		if err != nil {
			return nil, fmt.Errorf("marshalling pattern: %w", err)
		}
		ig.Pattern = patternText
	}

	buf := bytes.Buffer{}
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(ig)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (i *Input) GobDecode(data []byte) error {
	dec := gob.NewDecoder(bytes.NewBuffer(data))
	ig := inputGob{}
	err := dec.Decode(&ig)
	if err != nil {
		return err
	}

	i.Label = ig.Label
	i.Type = ig.Type
	i.Name = ig.Name
	i.Value = ig.Value
	i.Checked = ig.Checked
	i.Error = ig.Error
	i.Required = ig.Required
	i.Disabled = ig.Disabled
	i.MinLength = ig.MinLength
	i.MaxLength = ig.MaxLength
	i.Step = ig.Step
	i.Min = ig.Min
	i.Max = ig.Max

	if len(ig.Pattern) > 0 {
		pattern := &regexp.Regexp{}
		err = pattern.UnmarshalText(ig.Pattern)
		if err != nil {
			return fmt.Errorf("unmarshalling pattern: %w", err)
		}
		i.Pattern = pattern
	}

	return nil
}
