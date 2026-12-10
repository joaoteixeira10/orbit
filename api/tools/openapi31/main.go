// Command openapi31 turns swag's Swagger 2.0 output into the OpenAPI 3.1
// description the server serves (make swag): converted to 3.0 with
// kin-openapi, checked, then stamped 3.1. swag's output needs nothing more
// for 3.1: it never says nullable (3.1's type arrays) or exclusiveMinimum
// as a flag, and 3.0's "format: binary" stays a valid annotation.
//
// A module of its own, so the server's go.mod doesn't carry the converter.
// When swag 2 (OpenAPI 3.1 natively) is released, this goes.
//
//	go run . <swagger.json> <out dir>   → openapi.json, openapi.yaml
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"go.yaml.in/yaml/v4"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: openapi31 <swagger.json> <out dir>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "openapi31:", err)
		os.Exit(1)
	}
}

func run(in, outDir string) error {
	raw, err := os.ReadFile(filepath.Clean(in))
	if err != nil {
		return err
	}
	var v2 openapi2.T
	if err := json.Unmarshal(raw, &v2); err != nil {
		return fmt.Errorf("reading %s: %w", in, err)
	}
	v3, err := openapi2conv.ToV3(&v2)
	if err != nil {
		return fmt.Errorf("converting: %w", err)
	}
	if err := v3.Validate(context.Background()); err != nil {
		return fmt.Errorf("the converted description: %w", err)
	}
	v3.OpenAPI = "3.1.0"

	j, err := json.Marshal(v3)
	if err != nil {
		return err
	}
	var doc map[string]any // a plain tree; below the top, keys sorted
	if err := json.Unmarshal(j, &doc); err != nil {
		return err
	}
	keys := topKeys(doc)
	var pretty bytes.Buffer
	pretty.WriteString("{\n")
	for i, k := range keys {
		v, err := json.MarshalIndent(doc[k], "    ", "    ")
		if err != nil {
			return err
		}
		kj, _ := json.Marshal(k)
		fmt.Fprintf(&pretty, "    %s: %s", kj, v)
		if i < len(keys)-1 {
			pretty.WriteString(",")
		}
		pretty.WriteString("\n")
	}
	pretty.WriteString("}\n")
	if !json.Valid(pretty.Bytes()) {
		return fmt.Errorf("the JSON written isn't valid")
	}
	top := &yaml.Node{Kind: yaml.MappingNode}
	for _, k := range keys {
		var v yaml.Node
		if err := v.Encode(doc[k]); err != nil {
			return err
		}
		top.Content = append(top.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, &v)
	}
	// v3's style, as before: two-space indent and no line wrapping (v4 wraps
	// at 80 by default).
	y, err := yaml.Dump(top, yaml.WithV3Defaults(), yaml.WithIndent(2), yaml.WithLineWidth(-1))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "openapi.json"), pretty.Bytes(), 0o644); err != nil { //nolint:gosec // a committed, public document
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "openapi.yaml"), y, 0o644) //nolint:gosec // as above
}

// topKeys orders the document's top level as the specification lists it;
// anything else after, sorted.
func topKeys(doc map[string]any) []string {
	order := []string{"openapi", "info", "jsonSchemaDialect", "servers", "security", "tags", "externalDocs", "paths", "webhooks", "components"}
	var out []string
	seen := map[string]bool{}
	for _, k := range order {
		if _, ok := doc[k]; ok {
			out = append(out, k)
			seen[k] = true
		}
	}
	var rest []string
	for k := range doc {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}
