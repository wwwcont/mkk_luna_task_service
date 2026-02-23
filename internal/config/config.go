package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server        ServerConfig        `yaml:"server"`
	DB            DBConfig            `yaml:"db"`
	Redis         RedisConfig         `yaml:"redis"`
	JWT           JWTConfig           `yaml:"jwt"`
	RateLimit     RateLimitConfig     `yaml:"rate_limit"`
	Observability ObservabilityConfig `yaml:"observability"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
}

type DBConfig struct {
	Host            string `yaml:"host"`
	Port            string `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	Name            string `yaml:"name"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
	PingTimeout     string `yaml:"ping_timeout"`
}

type RedisConfig struct {
	Addr string `yaml:"addr"`
}

type JWTConfig struct {
	Secret string `yaml:"secret"`
	TTL    string `yaml:"ttl"`
}

type RateLimitConfig struct {
	Limit  int    `yaml:"limit"`
	Window string `yaml:"window"`
}

type ObservabilityConfig struct {
	LogLevel string `yaml:"log_level"`
}

func Load(path string) (*Config, error) {
	cfg := &Config{}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	if err := yaml.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("parse config yaml: %w", err)
	}

	overrideFromEnv(cfg)
	applyDefaults(cfg)
	return cfg, nil
}

func (c *Config) JWTTTL() time.Duration {
	d, _ := time.ParseDuration(c.JWT.TTL)
	return d
}

func (c *Config) DBConnMaxLifetime() time.Duration {
	d, _ := time.ParseDuration(c.DB.ConnMaxLifetime)
	return d
}

func (c *Config) DBPingTimeout() time.Duration {
	d, _ := time.ParseDuration(c.DB.PingTimeout)
	return d
}

func (c *Config) RateLimitWindow() time.Duration {
	d, _ := time.ParseDuration(c.RateLimit.Window)
	return d
}

func overrideFromEnv(cfg *Config) {
	overrideString(&cfg.Server.Port, "PORT")
	overrideString(&cfg.DB.Host, "DB_HOST")
	overrideString(&cfg.DB.Port, "DB_PORT")
	overrideString(&cfg.DB.User, "DB_USER")
	overrideString(&cfg.DB.Password, "DB_PASSWORD")
	overrideString(&cfg.DB.Name, "DB_NAME")
	overrideInt(&cfg.DB.MaxOpenConns, "DB_MAX_OPEN_CONNS")
	overrideInt(&cfg.DB.MaxIdleConns, "DB_MAX_IDLE_CONNS")
	overrideString(&cfg.DB.ConnMaxLifetime, "DB_CONN_MAX_LIFETIME")
	overrideString(&cfg.DB.PingTimeout, "DB_PING_TIMEOUT")
	overrideString(&cfg.Redis.Addr, "REDIS_ADDR")
	overrideString(&cfg.JWT.Secret, "JWT_SECRET")
	overrideString(&cfg.JWT.TTL, "JWT_TTL")
	overrideInt(&cfg.RateLimit.Limit, "RATE_LIMIT_LIMIT")
	overrideString(&cfg.RateLimit.Window, "RATE_LIMIT_WINDOW")
	overrideString(&cfg.Observability.LogLevel, "LOG_LEVEL")
}

func applyDefaults(cfg *Config) {
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}
	if cfg.DB.MaxOpenConns == 0 {
		cfg.DB.MaxOpenConns = 25
	}
	if cfg.DB.MaxIdleConns == 0 {
		cfg.DB.MaxIdleConns = 25
	}
	if cfg.DB.ConnMaxLifetime == "" {
		cfg.DB.ConnMaxLifetime = "5m"
	}
	if cfg.DB.PingTimeout == "" {
		cfg.DB.PingTimeout = "60s"
	}
	if cfg.JWT.TTL == "" {
		cfg.JWT.TTL = "24h"
	}
	if cfg.RateLimit.Limit == 0 {
		cfg.RateLimit.Limit = 100
	}
	if cfg.RateLimit.Window == "" {
		cfg.RateLimit.Window = "1m"
	}
}

func overrideString(dst *string, key string) {
	if v := os.Getenv(key); v != "" {
		*dst = v
	}
}

func overrideInt(dst *int, key string) {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dst = n
		}
	}
}
