package service

import (
	"encoding/json"
	"fmt"

	"github.com/Georgi-Progger/task-tracker-common/logger"
	"github.com/Georgi-Progger/task-tracker-email-sender/internal/domain/model"
	"gopkg.in/gomail.v2"
)

func makePool(poolSize int, logger logger.Logger, handler func(int, string)) (func(string), func()) {
	pool := make(chan int, poolSize)

	for i := 0; i < poolSize; i++ {
		pool <- i
	}

	handle := func(task string) {
		id := <-pool

		go func(workerID int, taskData string) {
			handler(workerID, taskData)

			pool <- workerID
		}(id, task)
	}

	wait := func() {
		for i := 0; i < poolSize; i++ {
			<-pool
		}
	}

	return handle, wait
}

func NewEmailHandler(cfg model.EmailConfig, logger logger.Logger) func(workerID int, taskData string) {
	return func(workerID int, taskData string) {
		logger.Info(fmt.Sprintf("Worker %d start process", workerID))

		var email model.Email
		if err := json.Unmarshal([]byte(taskData), &email); err != nil {
			logger.Error(err, fmt.Sprintf("Worker %d error", workerID))
			return
		}

		sendEmail(logger, email, cfg)
	}
}

func sendEmail(logger logger.Logger, email model.Email, emailcfg model.EmailConfig) {
	m := gomail.NewMessage()

	m.SetHeader("From", emailcfg.Login)
	m.SetHeader("To", email.Recipient)
	m.SetHeader("Subject", email.Subject)

	m.SetBody("text/plain", email.Body)

	d := gomail.NewDialer(emailcfg.Host, emailcfg.Port, emailcfg.Login, emailcfg.Password)
	d.SSL = true

	logger.Info("Message is sending...")
	if err := d.DialAndSend(m); err != nil {
		logger.Error(err, "Error send message to email")
	}

	logger.Info("Send is success!")
}

func HandleTask(poolSize int, emailCfg model.EmailConfig, logger logger.Logger) func(string) {
	emailHandler := NewEmailHandler(emailCfg, logger)
	handleTask, _ := makePool(poolSize, logger, emailHandler)
	return handleTask
}
