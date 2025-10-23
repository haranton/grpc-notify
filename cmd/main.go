package main

import (
	"fmt"
	"grpc-notify/internal/app"
	"grpc-notify/internal/config"
	"grpc-notify/internal/logger"
)

func main() {

	cfg := config.MustLoad()
	logger := logger.GetLogger(cfg.Env)
	fmt.Println(cfg)

	application := app.NewApp(logger, cfg.GRPC.Port, cfg)

	application.GRPCSrv.Run()

}
