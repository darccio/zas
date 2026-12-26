package zas

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	maxPageConfigBytes   = 64 * 1024
	maxPageConfigEntries = 256
	maxPageConfigError   = 512
)

// Rejected metadata must not be treated as absent: it may contain settings
// such as publish: false or template: false.
var errPageConfigRejected = errors.New("page metadata rejected")

func decodePageConfig(comment []byte, out interface{}) error {
	if len(comment) == 0 {
		return nil
	}
	if len(comment) > maxPageConfigBytes {
		return fmt.Errorf("%w: comment exceeds %d bytes", errPageConfigRejected, maxPageConfigBytes)
	}
	// Parsing into a Node does not run yaml.v3's pairwise duplicate-key
	// check. Validate the syntax tree before decoding it into Go maps.
	var doc yaml.Node
	if err := yaml.Unmarshal(comment, &doc); err != nil {
		return limitPageConfigError(err)
	}
	remaining := maxPageConfigEntries
	if err := checkPageConfigMappings(&doc, &remaining); err != nil {
		return err
	}
	return limitPageConfigError(doc.Decode(out))
}

func checkPageConfigMappings(node *yaml.Node, remaining *int) error {
	if node.Kind == yaml.MappingNode {
		*remaining -= len(node.Content) / 2
		if *remaining < 0 {
			return fmt.Errorf("%w: comment exceeds %d mapping entries", errPageConfigRejected, maxPageConfigEntries)
		}
		// Match yaml.v3's equality rule (kind and scalar value). Report the
		// first duplicate without including attacker-controlled key text.
		type keyID struct {
			kind  yaml.Kind
			value string
		}
		seen := make(map[keyID]int, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			id := keyID{key.Kind, key.Value}
			if line, ok := seen[id]; ok {
				return fmt.Errorf("%w: line %d: mapping key already defined at line %d", errPageConfigRejected, key.Line, line)
			}
			seen[id] = key.Line
		}
	}
	// Anchors are already in Content. Do not expand aliases here.
	for _, child := range node.Content {
		if err := checkPageConfigMappings(child, remaining); err != nil {
			return err
		}
	}
	return nil
}

func limitPageConfigError(err error) error {
	if err == nil {
		return nil
	}
	var typeErr *yaml.TypeError
	var message string
	if errors.As(err, &typeErr) && len(typeErr.Errors) > 0 {
		message = "yaml: " + typeErr.Errors[0]
	} else {
		message = err.Error()
	}
	if len(message) > maxPageConfigError {
		message = strings.ToValidUTF8(message[:maxPageConfigError-3], "") + "..."
	}
	return errors.New(message)
}
