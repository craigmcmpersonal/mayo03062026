package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mayo03062026/provider/backend/internal/configuration"
	"github.com/mayo03062026/provider/backend/internal/cryptography"
	"github.com/mayo03062026/provider/backend/internal/hint"
	"github.com/mayo03062026/provider/backend/internal/interaction"
	"github.com/mayo03062026/provider/backend/internal/oidc"
	"github.com/mayo03062026/provider/backend/internal/server"
)

const GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS = 10

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	applicationConfiguration, configurationError := configuration.Load()
	if configurationError != nil {
		log.Fatalf("failed to load configuration: %v", configurationError)
	}
	slog.Info("configuration loaded",
		"issuer", applicationConfiguration.Issuer,
		"listen_address", applicationConfiguration.ListenAddress,
		"spa_dist_path", applicationConfiguration.SinglePageApplicationDistributionPath,
		"hint_jwks_uri", applicationConfiguration.HintJwksUri,
		"hint_expected_issuer", applicationConfiguration.HintExpectedIssuer,
	)

	keyManager, keyManagerError := cryptography.NewKeyManager(applicationConfiguration.KeyFilePath)
	if keyManagerError != nil {
		log.Fatalf("failed to initialize key manager: %v", keyManagerError)
	}
	slog.Info("key manager initialized",
		"key_id", keyManager.KeyIdentifier,
		"key_file_path", applicationConfiguration.KeyFilePath,
	)

	hintValidationParameters := hint.HintValidationParameters{
		ExpectedAudience: applicationConfiguration.HintExpectedAudience,
		ExpectedIssuer:   applicationConfiguration.HintExpectedIssuer,
		JwksUri:          applicationConfiguration.HintJwksUri,
	}

	hintValidator, hintValidatorError := hint.NewHintValidator(hintValidationParameters)
	if hintValidatorError != nil {
		log.Fatalf("failed to initialize hint validator: %v", hintValidatorError)
	}
	slog.Info("hint validator initialized",
		"jwks_uri", applicationConfiguration.HintJwksUri,
		"expected_issuer", applicationConfiguration.HintExpectedIssuer,
	)

	interactionStore := interaction.NewInteractionStore()
	codeStore := oidc.NewAuthorizationCodeStore()

	discoveryDocument := oidc.BuildDiscoveryDocument(applicationConfiguration.Issuer)

	multiplexer := http.NewServeMux()

	registrationError := server.RegisterRoutes(
		multiplexer,
		discoveryDocument,
		keyManager,
		applicationConfiguration.ClientIdentifier,
		applicationConfiguration.ClientSecret,
		applicationConfiguration.Issuer,
		applicationConfiguration.InteractionCookieName,
		hintValidator,
		interactionStore,
		codeStore,
		applicationConfiguration.SinglePageApplicationDistributionPath,
	)
	if registrationError != nil {
		log.Fatalf("failed to register routes: %v", registrationError)
	}

	listenAddress := applicationConfiguration.ListenAddress

	httpServer := &http.Server{
		Addr:    listenAddress,
		Handler: multiplexer,
	}

	shutdownComplete := make(chan struct{})

	go waitForShutdownSignal(httpServer, shutdownComplete)

	slog.Info("Supplemental OIDC Provider starting",
		"listen_address", listenAddress,
		"issuer", applicationConfiguration.Issuer,
	)

	serveError := httpServer.ListenAndServe()
	isExpectedShutdown := errors.Is(serveError, http.ErrServerClosed)
	if !isExpectedShutdown {
		log.Fatalf("server failed: %v", serveError)
	}

	<-shutdownComplete
	slog.Info("server stopped")
}

func waitForShutdownSignal(httpServer *http.Server, shutdownComplete chan<- struct{}) {
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGINT, syscall.SIGTERM)

	receivedSignal := <-signalChannel
	slog.Info("shutdown signal received", "signal", receivedSignal.String())

	timeoutDuration := time.Duration(GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS) * time.Second
	shutdownContext, cancelFunction := context.WithTimeout(context.Background(), timeoutDuration)
	defer cancelFunction()

	shutdownError := httpServer.Shutdown(shutdownContext)
	if shutdownError != nil {
		slog.Error("graceful shutdown failed", "error", shutdownError.Error())
	}

	close(shutdownComplete)
}
