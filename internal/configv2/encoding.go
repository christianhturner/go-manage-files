package configv2

import (
	"encoding/json"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

func marshalConfig[T Config](cfg T) ([]byte, error) {
	ext := configType(cfg)

	switch ext {
	case "yaml", "yml":
		return yaml.Marshal(cfg)
	case "json":
		return json.Marshal(cfg)
	case "toml":
		return toml.Marshal(cfg)
	default:
		return json.Marshal(cfg)
	}
}

func configType[T Config](cfg T) string {
	v := cfg.Viper()
	configFile := v.ConfigFileUsed()

	ext := filepath.Ext(configFile)
	if ext != "" {
		ext = ext[1:] // removes leading dot
	}
	return ext
}
