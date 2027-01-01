// SPDX-License-Identifier: MIT

package qwen

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestModelsPreserveDistinctSelectableIDsInNativeOrder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	script := `#!/bin/sh
IFS= read -r request || exit 1
printf '%s\n' '{"type":"control_response","response":{"request_id":"1","subtype":"success","response":{}}}'
IFS= read -r request || exit 1
printf '%s\n' '{"type":"control_response","response":{"request_id":"2","subtype":"success","response":{"subtype":"get_available_models","models":[{"id":"z/model"},{"id":"a/model"},{"id":"z/model"}]}}}'
`
	if err := os.WriteFile(filepath.Join(dir, "qwen"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	models, err := (&Wrapper{}).Models(t.Context())
	if err != nil || !slices.Equal(models, []string{"z/model", "a/model"}) {
		t.Fatalf("models = %v, error = %v", models, err)
	}
}
