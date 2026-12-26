// SPDX-License-Identifier: MIT

package qwen

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/sessionbus/peer-common/modelcatalog"
)

func (*Wrapper) Models(ctx context.Context) ([]string, error) {
	cmd := modelcatalog.Command(ctx, "qwen", "--input-format", "stream-json", "--output-format", "stream-json")
	response, err := modelcatalog.Control(ctx, cmd, "initialize", "get_available_models")
	if err != nil {
		return nil, err
	}
	var catalog struct {
		Subtype string `json:"subtype"`
		Models  []struct {
			ID string `json:"id"`
		} `json:"models"`
	}
	if json.Unmarshal(response, &catalog) != nil || catalog.Subtype != "get_available_models" || catalog.Models == nil {
		return nil, errors.New("invalid Qwen model catalog")
	}
	models := make([]string, 0, len(catalog.Models))
	for _, model := range catalog.Models {
		models = append(models, model.ID)
	}
	return models, nil
}
