package project

import "os"

func SaveConfig(path string, config Config) error {
	data, err := MarshalConfig(config)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	return UnmarshalConfig(data)
}
