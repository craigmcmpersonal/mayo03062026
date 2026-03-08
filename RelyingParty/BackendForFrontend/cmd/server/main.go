package main

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/configuration"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/handlers"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/identity"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/middleware"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/oidc"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

const gracefulShutdownTimeout = 10 * time.Second
const apiPathPrefix = "/api/"
const contentTypeHtml = "text/html; charset=utf-8"
const contentTypeHeaderName = "Content-Type"
const errorMessageMethodNotAllowed = "method not allowed"
const indexFileName = "index.html"
const logMessageConfigurationLoaded = "configuration loaded successfully"
const logMessageServerShutdownComplete = "server shutdown complete"
const logMessageServerShutdownSignalReceived = "shutdown signal received, shutting down gracefully..."
const logMessageServerStarting = "server starting on port %d"
const routePatternApiCallbackSupplemental = "/api/callback/supplemental"
const routePatternApiSession = "/api/session"
const routePatternApiSessionStatus = "/api/session/status"
const routePatternApiUser = "/api/user"
const routePatternCatchAll = "/"

func main() {
	loadedConfiguration, loadError := configuration.LoadConfiguration()
	if loadError != nil {
		fmt.Fprintf(os.Stderr, "failed to load configuration: %v\n", loadError)
		os.Exit(1)
	}
	log.Println(logMessageConfigurationLoaded)

	sessionStore := session.NewInMemorySessionStore()

	entraTokenValidator, entraValidatorError := initializeEntraTokenValidator(loadedConfiguration)
	if entraValidatorError != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize Entra token validator: %v\n", entraValidatorError)
		os.Exit(1)
	}

	supplementalTokenValidator, supplementalValidatorError := initializeSupplementalTokenValidator(loadedConfiguration)
	if supplementalValidatorError != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize supplemental token validator: %v\n", supplementalValidatorError)
		os.Exit(1)
	}

	supplementalClient := initializeSupplementalClient(loadedConfiguration)

	sessionMiddleware := middleware.NewSessionMiddleware(sessionStore, loadedConfiguration.SessionCookieName)

	serveMux := buildServeMux(
		loadedConfiguration,
		sessionStore,
		entraTokenValidator,
		supplementalTokenValidator,
		supplementalClient,
		sessionMiddleware,
	)

	listenAddress := fmt.Sprintf(":%d", loadedConfiguration.ListeningPort)
	server := &http.Server{
		Addr:    listenAddress,
		Handler: serveMux,
	}

	startServerWithGracefulShutdown(server, loadedConfiguration.ListeningPort)
}

func buildServeMux(
	loadedConfiguration configuration.Configuration,
	sessionStore session.SessionStore,
	entraTokenValidator *identity.TokenValidator,
	supplementalTokenValidator *identity.TokenValidator,
	supplementalClient *oidc.SupplementalClient,
	sessionMiddleware func(http.Handler) http.Handler,
) *http.ServeMux {
	sessionEstablishmentHandler := handlers.NewSessionEstablishmentHandler(
		sessionStore,
		entraTokenValidator,
		loadedConfiguration.SessionCookieName,
		loadedConfiguration.SessionCookieSecure,
	)

	sessionStatusHandler := handlers.NewSessionStatusHandler(supplementalClient, sessionStore)
	wrappedSessionStatusHandler := sessionMiddleware(sessionStatusHandler)

	supplementalCallbackHandler := handlers.NewSupplementalCallbackHandler(
		supplementalClient,
		supplementalTokenValidator,
		sessionStore,
	)
	wrappedSupplementalCallbackHandler := sessionMiddleware(supplementalCallbackHandler)

	userHandler := handlers.NewUserHandler()
	wrappedUserHandler := sessionMiddleware(userHandler)

	sessionDeletionHandler := handlers.NewSessionDeletionHandler(
		sessionStore,
		loadedConfiguration.SessionCookieName,
		loadedConfiguration.SessionCookieSecure,
	)
	wrappedSessionDeletionHandler := sessionMiddleware(sessionDeletionHandler)

	spaHandler := newSinglePageApplicationHandler(loadedConfiguration.SinglePageApplicationDistributionPath)

	serveMux := http.NewServeMux()
	serveMux.HandleFunc(routePatternApiSession, createSessionRouteHandler(sessionEstablishmentHandler, wrappedSessionDeletionHandler))
	serveMux.Handle(routePatternApiSessionStatus, wrappedSessionStatusHandler)
	serveMux.Handle(routePatternApiCallbackSupplemental, wrappedSupplementalCallbackHandler)
	serveMux.Handle(routePatternApiUser, wrappedUserHandler)
	serveMux.Handle(routePatternCatchAll, spaHandler)

	result := serveMux
	return result
}

func createSessionRouteHandler(
	sessionEstablishmentHandler http.HandlerFunc,
	wrappedSessionDeletionHandler http.Handler,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			sessionEstablishmentHandler.ServeHTTP(responseWriter, request)
			return
		}
		if request.Method == http.MethodDelete {
			wrappedSessionDeletionHandler.ServeHTTP(responseWriter, request)
			return
		}
		http.Error(responseWriter, errorMessageMethodNotAllowed, http.StatusMethodNotAllowed)
	}
	return result
}

func initializeEntraTokenValidator(loadedConfiguration configuration.Configuration) (*identity.TokenValidator, error) {
	entraParameters := identity.TokenValidationParameters{
		Audience: loadedConfiguration.EntraExternalIdentityAudience,
		Issuer:   loadedConfiguration.EntraExternalIdentityIssuer,
		JwksUri:  loadedConfiguration.EntraExternalIdentityJwksUri,
	}
	result, initializationError := identity.NewTokenValidator(entraParameters)
	if initializationError != nil {
		return nil, initializationError
	}
	return result, nil
}

func initializeSupplementalClient(loadedConfiguration configuration.Configuration) *oidc.SupplementalClient {
	supplementalProviderConfiguration := oidc.SupplementalProviderConfiguration{
		AuthorizeEndpoint: loadedConfiguration.SupplementalProviderAuthorizeEndpoint,
		ClientIdentifier:  loadedConfiguration.SupplementalProviderClientIdentifier,
		ClientSecret:      loadedConfiguration.SupplementalProviderClientSecret,
		RedirectUri:       loadedConfiguration.SupplementalProviderRedirectUri,
		TokenEndpoint:     loadedConfiguration.SupplementalProviderTokenEndpoint,
	}
	result := oidc.NewSupplementalClient(supplementalProviderConfiguration)
	return result
}

func initializeSupplementalTokenValidator(loadedConfiguration configuration.Configuration) (*identity.TokenValidator, error) {
	supplementalParameters := identity.TokenValidationParameters{
		Audience: loadedConfiguration.SupplementalProviderClientIdentifier,
		Issuer:   loadedConfiguration.SupplementalProviderJwksUri,
		JwksUri:  loadedConfiguration.SupplementalProviderJwksUri,
	}
	result, initializationError := identity.NewTokenValidator(supplementalParameters)
	if initializationError != nil {
		return nil, initializationError
	}
	return result, nil
}

func newSinglePageApplicationHandler(distributionPath string) http.Handler {
	fileSystem := http.Dir(distributionPath)
	fileServer := http.FileServer(fileSystem)

	result := http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		requestedPath := request.URL.Path
		if strings.HasPrefix(requestedPath, apiPathPrefix) {
			http.NotFound(responseWriter, request)
			return
		}

		cleanedPath := filepath.Clean(requestedPath)
		fullPath := filepath.Join(distributionPath, cleanedPath)
		fileInfo, statError := os.Stat(fullPath)

		fileDoesNotExist := statError != nil
		if fileDoesNotExist {
			serveIndexHtml(responseWriter, request, distributionPath)
			return
		}

		pathIsDirectory := fileInfo.IsDir()
		if pathIsDirectory {
			serveIndexHtml(responseWriter, request, distributionPath)
			return
		}

		fileServer.ServeHTTP(responseWriter, request)
	})
	return result
}

func serveIndexHtml(responseWriter http.ResponseWriter, request *http.Request, distributionPath string) {
	indexFileContent, readError := fs.ReadFile(os.DirFS(distributionPath), indexFileName)
	if readError != nil {
		http.NotFound(responseWriter, request)
		return
	}
	responseWriter.Header().Set(contentTypeHeaderName, contentTypeHtml)
	responseWriter.WriteHeader(http.StatusOK)
	responseWriter.Write(indexFileContent)
}

func startServerWithGracefulShutdown(server *http.Server, listeningPort int) {
	shutdownChannel := make(chan os.Signal, 1)
	signal.Notify(shutdownChannel, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf(logMessageServerStarting, listeningPort)
		listenError := server.ListenAndServe()
		if listenError != nil && listenError != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "server listen error: %v\n", listenError)
			os.Exit(1)
		}
	}()

	<-shutdownChannel
	log.Println(logMessageServerShutdownSignalReceived)

	shutdownContext, cancelFunction := context.WithTimeout(context.Background(), gracefulShutdownTimeout)
	defer cancelFunction()

	shutdownError := server.Shutdown(shutdownContext)
	if shutdownError != nil {
		fmt.Fprintf(os.Stderr, "server shutdown error: %v\n", shutdownError)
		os.Exit(1)
	}

	log.Println(logMessageServerShutdownComplete)
}
