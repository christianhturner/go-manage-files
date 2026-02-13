package config

import (
	"bytes"
	"testing"
)

var initialApplicationConfig *ApplicationConfig = &ApplicationConfig{
	Workspaces: []Workspace{
		{
			"old name",
			"path/there",
			"reomte",
			"127.0.0.2",
			[]string{},
		},
	},
}

func TestApplicationConfig_MergeInNewConfig(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fileType  string
		initalCfg *ApplicationConfig
		newCfg    *ApplicationConfig
		wantErr   bool
	}{
		{
			"basic config merge; json",
			"json",
			initialApplicationConfig,
			&ApplicationConfig{
				Workspaces: []Workspace{
					{
						"new name",
						"path/here",
						"reomte/path",
						"127.0.0.1",
						[]string{},
					},
				},
			},
			false,
		},
		{
			"basic config merge; yaml",
			"yaml",
			initialApplicationConfig,
			&ApplicationConfig{
				Workspaces: []Workspace{
					{
						"new name",
						"path/here",
						"reomte/path",
						"127.0.0.1",
						[]string{},
					},
				},
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opt, _ := WithConfigFileTypePrompt(
				func() string { return tt.fileType },
			)
			configSvc, _ := NewConfigService(
				t.TempDir(),
				"go-manage-files",
				"config",
				opt,
			)
			InitConfigServiceStore(*configSvc)
			initialConfig, _ := configDecoder(tt.fileType, tt.initalCfg)
			configSvc.applicationConfig.viper.ReadConfig(bytes.NewBuffer(initialConfig))
			configSvc.applicationConfig.viper.Debug()
			gotErr := ConfigServiceStore.MergeInNewConfig(tt.newCfg)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("MergeInNewConfig() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("mergeInNewConnfig() succeeded unexpectedly")
			}
			configSvc.applicationConfig.viper.Debug()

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
