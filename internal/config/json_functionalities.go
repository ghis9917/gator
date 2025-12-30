package config

import (
	"encoding/json"
	"os"
	"path"
)

const CONFIG_FILE = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(userName string) error {

	c.CurrentUserName = userName

	if err := c.write(); err != nil {
		return err
	}

	return nil

}

func (c *Config) write() error {

	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configPath := path.Join(homeDir, CONFIG_FILE)

	if err = os.WriteFile(configPath, data, 0644); err != nil {
		return err
	}

	return nil

}

func Read() (Config, error) {

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}

	configPath := path.Join(homeDir, CONFIG_FILE)

	_, err = os.Stat(configPath)
	if os.IsNotExist(err) {
		return Config{}, err
	}
	body, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}

	var c Config

	if err := json.Unmarshal(body, &c); err != nil {
		return Config{}, err
	}

	return c, nil
}
