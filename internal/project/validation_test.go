package project

import (
	"path/filepath"
	"testing"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(c *Config) {},
			wantErr: false,
		},
		{
			name: "unsupported version",
			modify: func(c *Config) {
				c.Version = 99
			},
			wantErr: true,
		},
		{
			name: "empty project name",
			modify: func(c *Config) {
				c.Name = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace project name",
			modify: func(c *Config) {
				c.Name = "   "
			},
			wantErr: true,
		},
		{
			name: "empty entry point",
			modify: func(c *Config) {
				c.EntryPoint = ""
			},
			wantErr: true,
		},
		{
			name: "invalid entry point extension",
			modify: func(c *Config) {
				c.EntryPoint = "src/main.cpp"
			},
			wantErr: true,
		},
		{
			name: "absolute entry point path",
			modify: func(c *Config) {
				c.EntryPoint = filepath.Join(
					t.TempDir(), "main.st",
				)
			},
			wantErr: true,
		},
		{
			name: "entry point path traversal",
			modify: func(c *Config) {
				c.EntryPoint = "../main.st"
			},
			wantErr: true,
		},
		{
			name: "empty hardware configuration path",
			modify: func(c *Config) {
				c.HardwareConfig = ""
			},
			wantErr: true,
		},
		{
			name: "invalid hardware configuration extension",
			modify: func(c *Config) {
				c.HardwareConfig = "hardware.json"
			},
			wantErr: true,
		},
		{
			name: "absolute hardware configuration path",
			modify: func(c *Config) {
				c.HardwareConfig = filepath.Join(
					t.TempDir(), "hardware.yaml",
				)
			},
			wantErr: true,
		},
		{
			name: "hardware configuration path traversal",
			modify: func(c *Config) {
				c.HardwareConfig = "../hardware.yaml"
			},
			wantErr: true,
		},
		{
			name: "valid yml extension",
			modify: func(c *Config) {
				c.HardwareConfig = "hardware.yml"
			},
			wantErr: false,
		},
		{
			name: "valid nested entry point",
			modify: func(c *Config) {
				c.EntryPoint = "src/motor/main.st"
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := NewConfig("LedController")

			tt.modify(&config)

			err := config.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"Validate() error = %v, wantErr = %t",
					err,
					tt.wantErr,
				)
			}
		})
	}
}
