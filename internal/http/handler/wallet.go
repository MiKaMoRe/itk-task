package handler

import (
	"errors"

	"itk-task/internal/config"
	"itk-task/internal/http/response"
	"itk-task/internal/logger"
	"itk-task/internal/repository"
	"itk-task/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WalletHandler interface {
	GetWallet(*gin.Context)
	TransferMoney(*gin.Context)
	Transaction(*gin.Context)
}

type walletHandler struct {
	cfg           *config.Config
	walletService service.WalletService
}

func NewWalletHandler(cfg *config.Config, service service.WalletService) WalletHandler {
	return &walletHandler{cfg, service}
}

func (h *walletHandler) GetWallet(c *gin.Context) {
	uuidParam, ok := c.Params.Get("uuid")
	parsedUuid, err := uuid.Parse(uuidParam)
	if !ok || err != nil {
		response.NotFound(c, service.ErrWalletNotFound.Error())
		return
	}

	wallet, err := h.walletService.GetWallet(c, parsedUuid)

	switch {
	case err == nil:
		response.OK(c, wallet)
	case errors.Is(err, service.ErrWalletNotFound):
		response.NotFound(c, service.ErrWalletNotFound.Error())
	default:
		logger.Error("Unexpected error", "error", err)
		response.InternalServerError(c)
	}
}

type TransferBody struct {
	WalletFrom uuid.UUID `json:"walletFrom" binding:"required"`
	WalletTo   uuid.UUID `json:"walletTo" binding:"required"`
	Amount     float64   `json:"amount" binding:"required"`
}

func (h *walletHandler) TransferMoney(c *gin.Context) {
	var body TransferBody
	if err := c.BindJSON(&body); err != nil {
		logger.Info(err.Error())
		response.BadRequest(c, "invalid body")
		return
	}

	err := h.walletService.TransferMoney(
		c,
		body.WalletFrom,
		body.WalletTo,
		body.Amount,
	)
	switch {
	case err == nil:
		response.OK(c, "")
	case errors.Is(err, repository.ErrAmountNegative) ||
		errors.Is(err, repository.ErrWalletNotFound) ||
		errors.Is(err, repository.ErrSameWalletTransfer) ||
		errors.Is(err, repository.ErrInsufficientFunds):
		response.UnprocessableEntity(c, err.Error())
	default:
		response.InternalServerError(c)
	}
}

type TransactionBody struct {
	WalletUUID    uuid.UUID `json:"valletId"`
	OperationType string    `json:"operationType"`
	Amount        float64   `json:"amount"`
}

func (h *walletHandler) Transaction(c *gin.Context) {
	var body TransactionBody
	if err := c.BindJSON(&body); err != nil {
		logger.Info(err.Error())
		response.BadRequest(c, "invalid body")
		return
	}

	err := h.walletService.Transaction(c, body.WalletUUID, body.Amount, body.OperationType)
	switch {
	case err == nil:
		response.OK(c, "")
	case errors.Is(err, repository.ErrWalletNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrInvalidOperation):
		response.BadRequest(c, err.Error())
	default:
		response.InternalServerError(c)
	}
}
