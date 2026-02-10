package config_test

import (
	"testing"

	"go-manage-files/internal/service"
	"go-manage-files/internal/service/config"
	cfgsvc "go-manage-files/internal/service/config"
)

var jsonMergeExampleInitial = []byte(`
{
	"hello": {
		"foo": null,
		"pop": 123456
	}
}
`)

var jsonMergeExampleSrc = []byte(`
{
	"hello": {
		"foo": "foo str",
		"pop": "pop str"
	}
}
`)

func TestApplicationConfig_MergeInNewConfig(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fileType string
		newCfg   *config.ApplicationConfig
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opt, _ := cfgsvc.WithConfigFileTypePrompt(
				func() string { return tt.fileType },
			)
			configSvc, _ := cfgsvc.NewConfigService(
				t.TempDir(),
				"go-manage-files",
				"config",
				opt,
			)
			service.InitConfigServiceStore(configSvc)
			service.ConfigServiceStore.MergeInNewConfig(newCfg * cfgsvc.ApplicationConfig)
			// gotErr := (*configSvc).MergeInNewConfig(tt.newCfg)
			// if gotErr != nil {
			// 	if !tt.wantErr {
			// 		t.Errorf("MergeInNewConfig() failed: %v", gotErr)
			// 	}
			// 	return
			// }
			// if tt.wantErr {
			// 	t.Fatal("MergeInNewConfig() succeeded unexpectedly")
			// }
		})
	}
}
