package user

import "github.com/silly/testProject/internal/config"

var app *config.AppConfig

func SetState(appConfig *config.AppConfig) {
	app = appConfig
}
