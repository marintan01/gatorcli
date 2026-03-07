package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	pathFile, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	file, err := os.Open(pathFile)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	cfg := Config{}
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&cfg)

	if err != nil {
		return Config{}, fmt.Errorf("Not able to decode the file because %s", err)

	}

	return cfg, nil
}

func (cfg Config) SetUser(userName string) error {

	cfg.CurrentUserName = userName

	err := write(cfg)
	if err != nil {
		return err
	}
	return nil
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	path, _ := getConfigFilePath()

	return os.WriteFile(path, data, 0644)
}
func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Not able to retrive home directory")
	}

	return filepath.Join(homeDir, configFileName), nil
}
