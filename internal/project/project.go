package project

const (
	ConfigFilename = "controlforge.json"
	CurrentVersion = 1
)

type Config struct {
	Version        int    `json:"version"`
	Name           string `json:"name"`
	EntryPoint     string `json:"entryPoint"`
	HardwareConfig string `json:"hardwareConfig"`
}

type Project struct {
	Root   string
	Config Config
}

func NewConfig(name string) Config {
	return Config{
		Version:        CurrentVersion,
		Name:           name,
		EntryPoint:     "src/main.st",
		HardwareConfig: "hardware.yaml",
	}
}
