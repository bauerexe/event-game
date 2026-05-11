package config

import (
	"encoding/json"

	"github.com/spf13/afero"
)

type Config struct {
	Floors   int    `json:"Floors"`
	Monsters int    `json:"Monsters"`
	OpenAt   string `json:"OpenAt"`
	Duration int    `json:"Duration"`
}

type Loader struct {
	FS afero.Fs
}

func NewLoader(fs afero.Fs) *Loader {
	return &Loader{FS: fs}
}

func (l *Loader) Load(path string) (Config, error) {
	b, err := afero.ReadFile(l.FS, path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err = json.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
