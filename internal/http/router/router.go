package router

import (
	"itk-task/internal/app"
	"itk-task/internal/config"
	"itk-task/internal/http/response"

	"github.com/gin-gonic/gin"
)

func RegisterHandlers(r *gin.Engine, app *app.App, cfg *config.Config) {
	r.GET("/api/v1/wallets/:uuid", app.Handlers.Wallet.GetWallet)
	r.POST("/api/v1/wallet", app.Handlers.Wallet.Transaction)
	r.POST("/api/v1/wallet/transfer", app.Handlers.Wallet.TransferMoney)

	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, "not found")
	})
}
