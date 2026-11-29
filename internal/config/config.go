package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const fileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(userName string) error {
	if userName == "" {
		return fmt.Errorf("no username provided")
	}
	c.CurrentUserName = userName
	err := write(*c)
	if err != nil {
		return fmt.Errorf("error while writing config file: %v", err)
	}
	return nil
}

func Read() Config {
	path, err := getConfigPath()
	if err != nil {
		fmt.Printf("error while getting file path: %v\n", err)
		return Config{}
	}

	data, err := os.ReadFile(path + "/" + fileName)
	if err != nil {
		fmt.Printf("error while reading %s/%s: %v\n", path, fileName, err)
		return Config{}
	}

	cfg := &Config{}
	err = json.Unmarshal(data, cfg)
	if err != nil {
		fmt.Printf("error while unmarshaling config data: %v\n", err)
		return Config{}
	}
	return *cfg
}

func getConfigPath() (string, error) {
	return os.UserHomeDir()
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	path, err := getConfigPath()
	if err != nil {
		return err
	}

	err = os.WriteFile(path+"/"+fileName, data, 0644)
	return err
}
