package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestUpgradePreservesNullableAndTagGroups(t *testing.T) {
	const input = `openapi: 3.0.3
info: {title: Test, version: 1.0.0}
paths: {}
tags: [{name: connectivity.v1}]
x-tagGroups: [{name: Connectivity, tags: [connectivity.v1]}]
components:
  schemas:
    Example:
      type: string
      nullable: true
`
	var output bytes.Buffer
	if err := upgrade(t.Context(), []byte(input), &output); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"openapi: 3.1.0", "x-tagGroups:", "Connectivity", "string", "null"} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("missing %q in upgraded document:\n%s", want, &output)
		}
	}
	for _, unwanted := range []string{"nullable:", "parent:"} {
		if strings.Contains(output.String(), unwanted) {
			t.Fatalf("unexpected %q in upgraded document:\n%s", unwanted, &output)
		}
	}

	var rerun bytes.Buffer
	if err := upgrade(t.Context(), output.Bytes(), &rerun); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(output.Bytes(), rerun.Bytes()) {
		t.Fatal("upgrading a 3.1 input changed it")
	}
}
