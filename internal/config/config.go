package config

import (
	"encoding/json"
	"os"
)

const (
	configFileName = ".gatorconfig.json"
)

type Config struct {
	DbUrl       string `json:"db_url"`
	CurrentUser string `json:"current_user_name,omitempty"`
}

func (cfg *Config) SetUser(user string) error {
	cfg.CurrentUser = user
	configPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	encodedJson, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	err = os.WriteFile(configPath, encodedJson, os.FileMode(0777))
	if err != nil {
		return err
	}
	return nil
}

func Read() (Config, error) {
	configPath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	file, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}
	configDto := Config{}
	err = json.Unmarshal(file, &configDto)
	if err != nil {
		return Config{}, err
	}
	return configDto, nil
}

func getConfigFilePath() (string, error) {
	homePath, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configPath := homePath + "/" + configFileName
	return configPath, nil
}
