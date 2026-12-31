package config

import (
	"os"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/project-init/gommon/pkg/aws"
	"github.com/project-init/gommon/pkg/cfg"
	"github.com/project-init/gommon/pkg/cfg/configs"
	"github.com/project-init/gommon/pkg/sre/log"
	sre "github.com/project-init/project-admin/internal/sre"
)

const (
	AppName = "project-admin"

	EnvVarConfigFiles                    = "CONFIG_FILES"
	EnvVarConfigAWSSecretsManagerSecrets = "CONFIG_AWS_SECRETS_MANAGER_SECRETS"
)

type Config struct {
	// Service Information
	ServiceConfig configs.Service `env:"SERVICE" yaml:"service" safe:"true"`

	// Logging
	LoggingConfig log.Config `env:"LOGGING" yaml:"logging" safe:"true"`
}

var (
	configuration *Config = &Config{}
	once          sync.Once
)

func GetConfig() *Config {
	once.Do(func() {
		opts := []cfg.Option{}

		if configFiles, ok := os.LookupEnv(EnvVarConfigFiles); ok && len(configFiles) > 0 {
			opts = append(opts, cfg.NewFileOption(configFiles))
		}

		if smSecrets, ok := os.LookupEnv(EnvVarConfigAWSSecretsManagerSecrets); ok && len(smSecrets) > 0 {
			opts = append(opts, cfg.NewAWSSecretsManagerOption(secretsmanager.NewFromConfig(aws.GetConfig()), strings.Split(smSecrets, ",")...))
		}

		opts = append(opts, cfg.NewEnvOption())

		if err := cfg.LoadConfigs(configuration, opts...); err != nil {
			sre.LogFatal(err)
		}
		configuration.LoggingConfig.DefaultAttrs = map[string]any{
			"service":     AppName,
			"environment": configuration.ServiceConfig.Env,
		}
	})

	return configuration
}
