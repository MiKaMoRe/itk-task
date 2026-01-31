package app

import (
	"itk-task/internal/db"
	"itk-task/internal/http/handler"
	"itk-task/internal/repository"
	"itk-task/internal/service"

	"itk-task/internal/config"
)

type App struct {
	cfg      *config.Config
	Repos    *Repositories
	Services *Services
	Handlers *Handlers
}

type Repositories struct {
	Wallet repository.WalletRepository
}

type Services struct {
	Wallet service.WalletService
}

type Handlers struct {
	Wallet handler.WalletHandler
}

func NewApp(cfg *config.Config, db db.Database) *App {
	app := &App{}
	app.cfg = cfg

	app.Repos = &Repositories{
		Wallet: repository.NewWalletRepository(cfg, db),
	}

	app.Services = &Services{
		Wallet: service.NewWalletService(cfg, app.Repos.Wallet),
	}

	app.Handlers = &Handlers{
		Wallet: handler.NewWalletHandler(cfg, app.Services.Wallet),
	}

	return app
}
