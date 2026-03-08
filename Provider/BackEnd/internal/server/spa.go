package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const INDEX_FILE_NAME = "index.html"

var NON_SPA_PATH_PREFIXES = []string{
	"/api/",
	"/.well-known/",
}

var NON_SPA_EXACT_PATHS = []string{
	"/authorize",
	"/token",
}

func createSinglePageApplicationHandler(distributionPath string) http.HandlerFunc {
	absoluteDistributionPath, absoluteError := filepath.Abs(distributionPath)
	if absoluteError != nil {
		absoluteDistributionPath = distributionPath
	}

	fileServer := http.FileServer(http.Dir(absoluteDistributionPath))

	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		requestPath := request.URL.Path

		if isSinglePageApplicationPath(requestPath) {
			filePath := filepath.Join(absoluteDistributionPath, requestPath)
			_, statError := os.Stat(filePath)
			fileExists := statError == nil
			if !fileExists {
				indexPath := filepath.Join(absoluteDistributionPath, INDEX_FILE_NAME)
				http.ServeFile(responseWriter, request, indexPath)
				return
			}
		}

		fileServer.ServeHTTP(responseWriter, request)
	}
	return result
}

func isSinglePageApplicationPath(requestPath string) bool {
	for _, item := range NON_SPA_PATH_PREFIXES {
		hasPrefix := strings.HasPrefix(requestPath, item)
		if hasPrefix {
			return false
		}
	}

	for _, item := range NON_SPA_EXACT_PATHS {
		isExactMatch := requestPath == item
		if isExactMatch {
			return false
		}
	}

	result := true
	return result
}
