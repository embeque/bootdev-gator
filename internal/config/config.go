package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DB_URL          string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	file_path := fmt.Sprintf("%s/%s", home, configFileName)
	return file_path, nil
}

func Read() (Config, error) {
	var config Config

	file_path, err := getConfigFilePath()
	if err != nil {
		return config, err
	}

	data, err := os.ReadFile(file_path)
	if err != nil {
		return config, err
	}

	err = json.Unmarshal(data, &config)
	if err != nil {
		return config, err
	}

	return config, nil
}

func (c Config) SetUser(user string) error {
	c.CurrentUserName = user

	filepath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	os.WriteFile(filepath, data, 0644)
	return nil
}
