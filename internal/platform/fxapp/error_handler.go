package fxapp

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
)

type FxErrorHandler struct {
	logger logger.Logger
}

func NewFxErrorHandler(log logger.Logger) *FxErrorHandler {
	return &FxErrorHandler{logger: log}
}

func (h *FxErrorHandler) HandleError(e error) {
	h.logger.Error(e)
}
