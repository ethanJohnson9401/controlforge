package main

import "testing"

func TestDialogServiceUninitialized(t *testing.T) {
	service := &DialogService{}

	tests := []struct {
		name string
		run  func() (string, error)
	}{
		{
			name: "select project parent",
			run:  service.SelectProjectParent,
		},
		{
			name: "select project directory",
			run:  service.SelectProjectDirectory,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, err := tt.run()

			if err == nil {
				t.Fatal("expected initialization error")
			}

			if path != "" {
				t.Errorf("expected empty path, got %q", path)
			}
		})
	}
}
