package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/speakeasy-api/openapi/openapi"
)

func upgrade(ctx context.Context, input []byte, output io.Writer) error {
	doc, _, err := openapi.Unmarshal(ctx, bytes.NewReader(input), openapi.WithSkipValidation())
	if err != nil {
		return err
	}
	if strings.HasPrefix(doc.OpenAPI, "3.1.") {
		_, err := output.Write(input)
		return err
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.0.") {
		return fmt.Errorf("unsupported OpenAPI version %q", doc.OpenAPI)
	}

	// The upgrader can migrate tag group metadata to OpenAPI 3.2 tag parents
	// even when targeting 3.1. The Stack SDK still uses x-tagGroups.
	original, _, err := openapi.Unmarshal(ctx, bytes.NewReader(input), openapi.WithSkipValidation())
	if err != nil {
		return err
	}
	if _, err := openapi.Upgrade(ctx, doc, openapi.WithUpgradeTargetVersion("3.1.0")); err != nil {
		return err
	}
	doc.Tags = original.Tags
	doc.Extensions = original.Extensions
	return openapi.Marshal(ctx, doc, output)
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if err := upgrade(context.Background(), input, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
