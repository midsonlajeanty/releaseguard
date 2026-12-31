package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

// AppendException edits the YAML tree so the owner's comments and layout survive.
func AppendException(path string, e model.RiskAcceptance) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data, err = []byte("version: 1\n"), nil
	}
	if err != nil {
		return err
	}
	if _, err := Parse(data); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("%w: %s is not a YAML mapping", ErrInvalid, path)
	}
	var item yaml.Node
	if err := item.Encode(e); err != nil {
		return err
	}
	root := doc.Content[0]
	list := mappingValue(root, "exceptions")
	if list == nil {
		list = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "exceptions"}, list)
	}
	if list.Kind != yaml.SequenceNode {
		return fmt.Errorf("%w: exceptions in %s is not a list", ErrInvalid, path)
	}
	list.Style = 0
	list.Content = append(list.Content, &item)
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	if _, err := Parse(out.Bytes()); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644) //nolint:gosec // the project configuration is meant to be committed and read by every collaborator
}

func mappingValue(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}
