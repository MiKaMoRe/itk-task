package repository

import (
	"errors"

	"itk-task/internal/config"
	"itk-task/internal/db"
	"itk-task/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInsufficientFunds  = errors.New("insufficient funds")
	ErrAmountNegative     = errors.New("amount must be positive")
	ErrSameWalletTransfer = errors.New("cannot transfer to same wallet")
	ErrWalletNotFound     = errors.New("wallet not found")
)

type WalletRepository interface {
	GetWallet(ctx *gin.Context, uuid uuid.UUID) (*models.Wallet, error)
	TransferMoney(ctx *gin.Context, uuidFrom uuid.UUID, uuidTo uuid.UUID, amount float64) error
	Transaction(ctx *gin.Context, uuid uuid.UUID, amount float64) error
}

type walletRepository struct {
	cfg *config.Config
	db  db.Database
}

func NewWalletRepository(cfg *config.Config, db db.Database) WalletRepository {
	return &walletRepository{cfg, db}
}

func (r *walletRepository) GetWallet(ctx *gin.Context, uuid uuid.UUID) (*models.Wallet, error) {
	var wallet models.Wallet
	err := r.db.WithContext(ctx).Where("uuid = ?", uuid).First(&wallet).Error
	if err != nil {
		return nil, err
	}

	return &wallet, nil
}

func (r *walletRepository) TransferMoney(ctx *gin.Context, uuidFrom uuid.UUID, uuidTo uuid.UUID, amount float64) error {
	if amount <= 0 {
		return ErrAmountNegative
	}

	if uuidFrom == uuidTo {
		return ErrSameWalletTransfer
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var walletFrom, walletTo models.Wallet

		walletFrom, walletTo, err := r.lockWallets(tx, uuidFrom, uuidTo)
		if err != nil {
			return err
		}

		if walletFrom.Amount < amount {
			return ErrInsufficientFunds
		}

		walletFrom.Amount -= amount
		walletTo.Amount += amount

		if err := tx.Save(&walletFrom).Error; err != nil {
			return err
		}
		if err := tx.Save(&walletTo).Error; err != nil {
			return err
		}
		return nil
	})
}

// Lock wallets in consistent order to prevent deadlocks
// If in the same time lock two same wallets in different orders
func (r *walletRepository) lockWallets(tx *gorm.DB, uuidFrom, uuidTo uuid.UUID) (walletFrom, walletTo models.Wallet, err error) {
	firstID, secondID := uuidFrom, uuidTo
	fromIsFirst := true

	if uuidFrom.String() > uuidTo.String() {
		firstID, secondID = secondID, firstID
		fromIsFirst = false
	}

	var first, second models.Wallet

	if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&first, firstID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return walletFrom, walletTo, ErrWalletNotFound
		}
		return walletFrom, walletTo, err
	}

	if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&second, secondID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return walletFrom, walletTo, ErrWalletNotFound
		}
		return walletFrom, walletTo, err
	}

	if fromIsFirst {
		return first, second, nil
	}
	return second, first, nil
}

func (r *walletRepository) Transaction(ctx *gin.Context, uuid uuid.UUID, amount float64) error {
	result := r.db.Model(&models.Wallet{}).
		Where("uuid = ? AND amount + ? >= 0", uuid, amount).
		Update("amount", gorm.Expr("amount + ?", amount))

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrWalletNotFound
	}

	return nil
}
