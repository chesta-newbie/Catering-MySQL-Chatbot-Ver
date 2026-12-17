package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang-web/internal/config"
	"golang-web/internal/validator"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/form/v4"
)

const readHeaderTimeout = 5 * time.Second

func main() {
	envConfig := config.NewEnvConfig()
	logger := config.NewLogger(envConfig)
	db := config.NewDB(envConfig, logger)
	chiRouter := chi.NewRouter()
	decoder := form.NewDecoder()
	validator := validator.NewValidator()
	redisClient := config.NewRedisClient(envConfig, logger)

	defer db.Close()
	defer redisClient.Close()

	app := &http.Server{
		Addr:              envConfig.ADDR,
		Handler:           chiRouter,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	config.Bootstrap(&config.BootstrapConfig{
		Logger:      logger,
		App:         chiRouter,
		DB:          db,
		RedisClient: redisClient,
		Decoder:     decoder,
		Validator:   validator,
	})

	displayAddr := envConfig.ADDR
	if strings.HasPrefix(displayAddr, ":") {
		displayAddr = "localhost" + displayAddr
	}
	fmt.Printf("Server running in http://%s\n", displayAddr)
	if err := app.ListenAndServe(); err != nil {
		panic(err)
	}
}
