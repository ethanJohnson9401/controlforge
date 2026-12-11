package project

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

func (c Config) Validate() error {
	if c.Version != CurrentVersion {
		return fmt.Errorf(
			"unsupported configuration version: %d",
			c.Version,
		)
	}

	if strings.TrimSpace(c.Name) == "" {
		return errors.New("project name cannot be empty")
	}

	if !filepath.IsLocal(c.EntryPoint) {
		return errors.New("entry point must be a local relative path")
	}

	if filepath.Ext(c.EntryPoint) != ".st" {
		return errors.New("entry point must have a .st extension")
	}

	if !filepath.IsLocal(c.HardwareConfig) {
		return errors.New("hardware configuration must be a local relative path")
	}

	ext := filepath.Ext(c.HardwareConfig)

	if ext != ".yaml" && ext != ".yml" {
		return errors.New("hardware configuration must have a .yaml or .yml extension")
	}

	return nil
}
