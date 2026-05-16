package app

import (
	"context"
	"encoding/json"
	"os"

	"github.com/Georgi-Progger/task-tracker-common/configurator"
	"github.com/Georgi-Progger/task-tracker-common/kafka/consumer"
	"github.com/Georgi-Progger/task-tracker-common/logger"
	"github.com/Georgi-Progger/task-tracker-email-sender/internal/domain/model"
	"github.com/Georgi-Progger/task-tracker-email-sender/internal/service"
)

const (
	poolSize = 5
)

func Run() {
	logger := logger.NewLogger()

	cfg, err := configurator.LoadConfig()
	if err != nil {
		logger.Error(err, "Failed to load config")
		os.Exit(1)
	}

	emailCfg := model.EmailConfig{
		Host:     cfg.GetEmailHost(),
		Port:     cfg.GetEmailPort(),
		Login:    cfg.GetEmailLogin(),
		Password: cfg.GetEmailPassword(),
	}

	handleTask := service.HandleTask(poolSize, emailCfg, logger)
	ctx := context.Background()

	consumer := consumer.NewConsumer(
		cfg.GetBrokers(),
		cfg.GetEmailTopic(),
		cfg.GetDLQTopic(),
		logger,
	)
	consumer.Start(ctx, func(ctx context.Context, msg []byte) error {
		var data map[string]interface{}

		if err := json.Unmarshal(msg, &data); err != nil {
			logger.Error(err, "Error parsing JSON")
		}

		handleTask(string(msg))

		return nil
	})
}
