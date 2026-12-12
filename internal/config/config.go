package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Database    DatabaseConfig    `mapstructure:"database"`
	Scheduler   SchedulerConfig   `mapstructure:"scheduler"`
	MarketData  MarketDataConfig  `mapstructure:"market_data"`
	Ifame       IFrameConfig      `mapstructure:"iframe"`
	Fuyao       FuyaoConfig       `mapstructure:"fuyao"`
	ChanService ChanServiceConfig `mapstructure:"chan_service"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

type SchedulerConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Interval string `mapstructure:"interval"`
}

type MarketDataConfig struct {
	Source     string `mapstructure:"source"`
	APIKey     string `mapstructure:"api_key"`
	RetryTimes int    `mapstructure:"retry_times"`
}

type IFrameConfig struct {
	Tonghuashun string `mapstructure:"tonghuashun"`
	Eastmoney   string `mapstructure:"eastmoney"`
	Xueqiu      string `mapstructure:"xueqiu"`
}

type FuyaoConfig struct {
	APIKey string `mapstructure:"api_key"`
	APIURL string `mapstructure:"api_url"`
}

type ChanServiceConfig struct {
	URL     string `mapstructure:"url"`
	Mode    string `mapstructure:"mode"` // "http" or "legacy"
	Timeout int    `mapstructure:"timeout"`
	Retry   int    `mapstructure:"retry"`
}

func LoadConfig(path string) (*Config, error) {
	v := viper.New()
	setConfigDefaults(v)

	if envPath := os.Getenv("LAKE_CONFIG_FILE"); envPath != "" {
		path = envPath
	}
	if path != "" {
		v.SetConfigFile(path)
		v.SetConfigType("yaml")
		if err := v.ReadInConfig(); err != nil {
			if _, ok := err.(*os.PathError); !ok {
				return nil, err
			}
		}
	}

	v.SetEnvPrefix("LAKE")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	bindEnvironment(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setConfigDefaults(v *viper.Viper) {
	v.SetDefault("server.port", "9080")
	v.SetDefault("server.mode", "release")
	v.SetDefault("database.host", "127.0.0.1")
	v.SetDefault("database.port", 3306)
	v.SetDefault("database.user", "root")
	v.SetDefault("database.password", "")
	v.SetDefault("database.dbname", "stock_system")
	v.SetDefault("scheduler.enabled", true)
	v.SetDefault("scheduler.interval", "30s")
	v.SetDefault("market_data.retry_times", 3)
	v.SetDefault("fuyao.api_url", "https://fuyao.aicubes.cn")
	v.SetDefault("chan_service.url", "http://localhost:9081")
	v.SetDefault("chan_service.mode", "http")
	v.SetDefault("chan_service.timeout", 30)
	v.SetDefault("chan_service.retry", 2)
}

func bindEnvironment(v *viper.Viper) {
	bindings := map[string][]string{
		"server.port":        {"LAKE_SERVER_PORT", "SERVER_PORT"},
		"server.mode":        {"LAKE_SERVER_MODE", "SERVER_MODE"},
		"database.host":      {"LAKE_DATABASE_HOST", "DB_HOST"},
		"database.port":      {"LAKE_DATABASE_PORT", "DB_PORT"},
		"database.user":      {"LAKE_DATABASE_USER", "DB_USER"},
		"database.password":  {"LAKE_DATABASE_PASSWORD", "DB_PASSWORD"},
		"database.dbname":    {"LAKE_DATABASE_DBNAME", "DB_NAME"},
		"scheduler.enabled":  {"LAKE_SCHEDULER_ENABLED", "SCHEDULER_ENABLED"},
		"scheduler.interval": {"LAKE_SCHEDULER_INTERVAL", "SCHEDULER_INTERVAL"},
		"fuyao.api_key":      {"LAKE_FUYAO_API_KEY", "FUYAO_API_KEY"},
		"fuyao.api_url":      {"LAKE_FUYAO_API_URL", "FUYAO_API_URL"},
		"chan_service.url":   {"LAKE_CHAN_SERVICE_URL", "CHAN_SERVICE_URL"},
		"chan_service.mode":  {"LAKE_CHAN_SERVICE_MODE", "CHAN_SERVICE_MODE"},
		"chan_service.timeout": {
			"LAKE_CHAN_SERVICE_TIMEOUT",
			"CHAN_SERVICE_TIMEOUT",
		},
		"chan_service.retry": {
			"LAKE_CHAN_SERVICE_RETRY",
			"CHAN_SERVICE_RETRY",
		},
	}
	for key, envs := range bindings {
		_ = v.BindEnv(append([]string{key}, envs...)...)
	}
}
