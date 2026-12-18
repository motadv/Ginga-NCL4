package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/goccy/go-yaml"

	"ncl4/engine/config/env"
)

type Config struct {
	Broker struct {
		URL      string `yaml:"url"`
		ClientID string `yaml:"client_id"`
	} `yaml:"broker"`
	NCL struct {
		Filepath string `yaml:"filepath"`
	} `yaml:"ncl"`
	App struct {
		ServiceId string `yaml:"service_id"`
		AppId     string `yaml:"app_id"`
	} `yaml:"app"`
	Dynamic        bool          `yaml:"-"`
	TV30           bool          `yaml:"-"`
	RedisURL       string        `yaml:"-"`
	PublishMetrics bool          `yaml:"-"`
	ExpectPlayer   bool          `yaml:"-"`
	ScriptDeadline time.Duration `yaml:"-"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func Resolve(path string) (*Config, error) {
	cfg, err := Load(path)
	if err != nil {
		return nil, err
	}

	r := env.ResolveOS(cfg.defaults())

	cfg.Broker.URL = r.Engine.BrokerURL
	cfg.Broker.ClientID = r.Engine.ClientID
	cfg.NCL.Filepath = r.Engine.DocumentPath
	cfg.App.ServiceId = r.Engine.ServiceID
	cfg.App.AppId = r.Engine.AppID
	cfg.Dynamic = r.Engine.Dynamic
	cfg.TV30 = r.Engine.TV30
	cfg.RedisURL = r.Engine.RedisURL
	if cfg.TV30 && cfg.RedisURL == "" {
		return nil, fmt.Errorf("%s=%s needs %s", env.VarLifecycle, env.LifecycleTV30, env.VarRedisURL)
	}
	cfg.PublishMetrics = r.Engine.PublishMetrics
	cfg.ExpectPlayer = r.Engine.ExpectPlayer
	cfg.ScriptDeadline = r.Engine.ScriptDeadline

	return cfg, nil
}

func (c *Config) defaults() env.Defaults {
	bundleDir := filepath.Dir(c.NCL.Filepath)
	d := env.Standard
	d.App = filepath.Base(bundleDir)
	d.AppsDir = filepath.Dir(bundleDir)
	d.ServiceID = c.App.ServiceId
	d.AppID = c.App.AppId
	d.BrokerURL = c.Broker.URL
	d.ClientID = c.Broker.ClientID
	return d
}
