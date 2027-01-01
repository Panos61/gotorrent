package config

import (
	"os"

	"github.com/BurntSushi/toml"
)

const configPath = "config.toml"

type Config struct {
	Theme         string `toml:"theme"`
	DownloadDir   string `toml:"download_dir"`
	UploadToPeers bool   `toml:"upload_to_peers"`
}

func Save(config Config) error {
	file, err := os.Create(configPath)
	if err != nil {
		return err
	}
	defer file.Close()
	return toml.NewEncoder(file).Encode(config)
}

func Load(path string) (Config, error) {
	// Keys missing from the file keep these defaults.
	cfg := Config{UploadToPeers: true}

	_, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}
