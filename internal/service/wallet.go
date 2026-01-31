package service

import (
	"errors"

	"itk-task/internal/config"
	"itk-task/internal/models"
	"itk-task/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrWalletNotFound   = errors.New("wallet not found")
	ErrInvalidOperation = errors.New("operation invalid")
)

type WalletService interface {
	GetWallet(ctx *gin.Context, uuid uuid.UUID) (*models.Wallet, error)
	TransferMoney(ctx *gin.Context, uuidFrom uuid.UUID, uuidTo uuid.UUID, amount float64) error
	Transaction(ctx *gin.Context, uuid uuid.UUID, amount float64, operation string) error
}

type walletService struct {
	cfg        *config.Config
	walletRepo repository.WalletRepository
}

func NewWalletService(cfg *config.Config, repo repository.WalletRepository) WalletService {
	return &walletService{cfg, repo}
}

func (s *walletService) GetWallet(ctx *gin.Context, uuid uuid.UUID) (*models.Wallet, error) {
	user, err := s.walletRepo.GetWallet(ctx, uuid)

	switch {
	case err == nil:
		return user, nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, ErrWalletNotFound
	default:
		return nil, err
	}
}

func (s *walletService) TransferMoney(ctx *gin.Context, uuidFrom uuid.UUID, uuidTo uuid.UUID, amount float64) error {
	return s.walletRepo.TransferMoney(ctx, uuidFrom, uuidTo, amount)
}

func (s *walletService) Transaction(ctx *gin.Context, uuid uuid.UUID, amount float64, operation string) error {
	switch operation {
	case models.Deposit:
		return s.walletRepo.Transaction(ctx, uuid, amount)
	case models.Withdraw:
		return s.walletRepo.Transaction(ctx, uuid, -amount)
	default:
		return ErrInvalidOperation
	}
}
