package defaultLogger

import (
	"os"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/constants"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/logrous"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
)

func GetLogger() logger.Logger {
	switch os.Getenv("LogConfig_LogType") {
	case "Logrus":
		return logrous.NewLogrusLogger(
			&config.LogOptions{LogType: models.Logrus, CallerEnabled: false},
			constants.Dev,
		)
	case "Zap", "":
		return zap.NewZapLogger(
			&config.LogOptions{LogType: models.Zap, CallerEnabled: false},
			constants.Dev,
		)
	default:
		return nil
	}
}
