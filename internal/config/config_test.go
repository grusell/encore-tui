package config_test

import (
	"testing"

	"github.com/grusell/encore-tui/internal/config"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    *config.Config
		wantErr bool
	}{
		{
			name: "valid config",
			path: "../../testdata/config.json",
			want: &config.Config{
				Instances: []config.EncoreInstance{
					config.NewEncoreInstance("http://localhost:8080", nil),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.LoadConfig(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(got.Instances) != len(tt.want.Instances) {
				t.Errorf("LoadConfig() returned %d instances, want %d", len(got.Instances), len(tt.want.Instances))
			}
			err = config.SaveConfig(got)
			if err != nil {
				t.Errorf("SaveConfig() error = %v", err)
			}
		})
	}
}
