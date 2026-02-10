package config

import (
	"encoding/json"
	"errors"
	"fmt"

	"go-manage-files/internal/config"

	"go.yaml.in/yaml/v3"
)

func configDecoder(fileType string, cfg any) ([]byte, error) {
	switch fileType {
	case "json":
		return json.Marshal(cfg)

	case "yaml":
		return yaml.Marshal(cfg)

	case "yml":
		return yaml.Marshal(cfg)

	default:
		return nil, fmt.Errorf("unsupported file type, config must be: %v", config.ConfigSupportedFileTypes)
	}
}

func configEncoder(fileType string, data []byte, cfg any) error {
	switch fileType {
	case "json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			if errors.Is(err, &json.InvalidUnmarshalError{}) {
				return fmt.Errorf("cfg must be a non-nil pointer; error cfg provided is invalid %w", err)
			}
			return fmt.Errorf("error unmarshalling config: %w", err)
		}
		return nil

	case "yaml":
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("error unmarshalling config: %w", err)
		}
		return nil

	case "yml":

		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("error unmarshalling config: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("unsupported file type, config must be: %v", config.ConfigSupportedFileTypes)
	}
}
