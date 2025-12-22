package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFilepath = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getFilepath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	filepath := filepath.Join(home, configFilepath)

	return filepath, nil

}

func Read() (Config, error) {
	var config Config
	filepath, err := getFilepath()
	if err != nil {
		return config, err
	}

	data, err := os.ReadFile(filepath)
	if err != nil {
		return config, err
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return config, err
	}

	return config, nil
}

func write(config Config) error {
	filepath, err := getFilepath()
	if err != nil {
		return err
	}

	data, err := json.Marshal(config)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath, data, 0644)
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username
	return write(*c)
}
