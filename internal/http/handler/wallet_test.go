package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"itk-task/internal/config"
	"itk-task/internal/db"
	"itk-task/internal/logger"
	"itk-task/internal/models"
	"itk-task/internal/repository"
	"itk-task/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type WalletHandlerTestSuite struct {
	suite.Suite
	handler WalletHandler
	router  *gin.Engine
	cfg     *config.Config
}

func (suite *WalletHandlerTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)

	suite.cfg = config.NewConfig("config.env.test")

	logger.MustInit(config.EnvTest)

	err := db.Connect(suite.cfg)
	assert.NoError(suite.T(), err)
}

func (suite *WalletHandlerTestSuite) SetupTest() {
	db.GetDB().Exec("TRUNCATE TABLE wallets RESTART IDENTITY CASCADE")

	repo := repository.NewWalletRepository(suite.cfg, db.GetDB())
	svc := service.NewWalletService(suite.cfg, repo)
	suite.handler = NewWalletHandler(suite.cfg, svc)

	suite.router = gin.New()
	suite.router.GET("/wallet/:uuid", suite.handler.GetWallet)
	suite.router.POST("/transfer", suite.handler.TransferMoney)
	suite.router.POST("/transaction", suite.handler.Transaction)
}

func (suite *WalletHandlerTestSuite) TearDownSuite() {
	err := db.Close()
	if err != nil {
		log.Fatal("error tear down suite: ", err)
	}
}

func (suite *WalletHandlerTestSuite) createWallet(amount float64) *models.Wallet {
	wallet := &models.Wallet{
		Amount: amount,
	}
	err := db.GetDB().Create(wallet).Error
	assert.NoError(suite.T(), err)
	return wallet
}

func (suite *WalletHandlerTestSuite) TestGetWallet_Success() {
	wallet := suite.createWallet(100.50)
	url := fmt.Sprintf("/wallet/%s", wallet.UUID.String())

	req, _ := http.NewRequest("GET", url, nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	data := response["data"].(map[string]any)
	assert.Equal(suite.T(), wallet.UUID.String(), data["uuid"])
	assert.Equal(suite.T(), 100.50, data["amount"])
}

func (suite *WalletHandlerTestSuite) TestGetWallet_NotFound() {
	randomUUID := uuid.New()
	url := fmt.Sprintf("/wallet/%s", randomUUID.String())

	req, _ := http.NewRequest("GET", url, nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *WalletHandlerTestSuite) TestGetWallet_InvalidUUID() {
	url := "/wallet/invalid-uuid"

	req, _ := http.NewRequest("GET", url, nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *WalletHandlerTestSuite) TestTransferMoney_Success() {
	walletFrom := suite.createWallet(100.0)
	walletTo := suite.createWallet(50.0)

	body := TransferBody{
		WalletFrom: walletFrom.UUID,
		WalletTo:   walletTo.UUID,
		Amount:     30.0,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transfer", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var updatedFrom, updatedTo models.Wallet
	db.GetDB().First(&updatedFrom, walletFrom.UUID)
	db.GetDB().First(&updatedTo, walletTo.UUID)

	assert.Equal(suite.T(), 70.0, updatedFrom.Amount)
	assert.Equal(suite.T(), 80.0, updatedTo.Amount)
}

func (suite *WalletHandlerTestSuite) TestTransferMoney_InsufficientFunds() {
	walletFrom := suite.createWallet(50.0)
	walletTo := suite.createWallet(100.0)

	body := TransferBody{
		WalletFrom: walletFrom.UUID,
		WalletTo:   walletTo.UUID,
		Amount:     100.0,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transfer", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnprocessableEntity, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.Contains(suite.T(), response["error"], "insufficient funds")
}

func (suite *WalletHandlerTestSuite) TestTransferMoney_SameWallet() {
	wallet := suite.createWallet(100.0)

	body := TransferBody{
		WalletFrom: wallet.UUID,
		WalletTo:   wallet.UUID,
		Amount:     10.0,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transfer", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnprocessableEntity, w.Code)
}

func (suite *WalletHandlerTestSuite) TestTransferMoney_InvalidBody() {
	invalidBody := `{"invalid": "body"}`

	req, _ := http.NewRequest("POST", "/transfer", bytes.NewBufferString(invalidBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *WalletHandlerTestSuite) TestTransaction_Deposit() {
	wallet := suite.createWallet(100.0)

	body := TransactionBody{
		WalletUUID:    wallet.UUID,
		OperationType: models.Deposit,
		Amount:        50.0,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transaction", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var updated models.Wallet
	db.GetDB().First(&updated, wallet.UUID)
	assert.Equal(suite.T(), 150.0, updated.Amount)
}

func (suite *WalletHandlerTestSuite) TestTransaction_Withdrawal() {
	wallet := suite.createWallet(100.0)

	body := TransactionBody{
		WalletUUID:    wallet.UUID,
		OperationType: models.Withdraw,
		Amount:        30.0,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transaction", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var updated models.Wallet
	db.GetDB().First(&updated, wallet.UUID)
	assert.Equal(suite.T(), 70.0, updated.Amount)
}

func (suite *WalletHandlerTestSuite) TestTransaction_WalletNotFound() {
	randomUUID := uuid.New()

	body := TransactionBody{
		WalletUUID:    randomUUID,
		OperationType: models.Deposit,
		Amount:        50.0,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transaction", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func TestWalletHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(WalletHandlerTestSuite))
}
