package state

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
)

type ServerConfig struct {
	Address string `json:"address"`
}
type Config struct {
	ServerConfig ServerConfig `json:"server_config"`
}

func (self *Config) Validate() error {
	return nil
}

var defaultConfig = Config {
	ServerConfig: ServerConfig {
		Address: "localhost:8080",
	},
}

var Current *Config = nil

func ReadSettings(path string) (*Config, error) {
	var file, err = os.ReadFile(path)
	if err != nil {
		slog.Info("The config file was not fould. Creating a new one...")
		if err := writeSettingsFile(path, &defaultConfig); err != nil {
			return nil, fmt.Errorf("Failed to create the config file: %s", err.Error())
		}
		return &defaultConfig, nil
	}

	var outp = Config{}
	if err := json.Unmarshal(file, &outp); err != nil {
		return nil, fmt.Errorf("Failed to parse a config file: %s", err.Error())
	}

	if err := outp.Validate(); err != nil {
		return nil, fmt.Errorf("The read config is invalid: %s", err.Error())
	}

	return &outp, nil
}

func writeSettingsFile(path string, value *Config) error {
	var file, err = os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var body, jsonErr = json.MarshalIndent(value, "", "  ")
	if jsonErr != nil {
		return err
	}

	_, err = fmt.Fprint(file, string(body))
	return err
}

// Saves setting in the save file for persistance
func SaveSettings(path string, newConfig *Config) error {
	if err := newConfig.Validate(); err != nil {
		return fmt.Errorf("The config you are trying to save is invalid: %s", err.Error())
	}
	return writeSettingsFile(path, newConfig)
}
