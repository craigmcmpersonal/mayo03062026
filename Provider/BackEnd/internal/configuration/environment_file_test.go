package configuration

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvironmentFileReturnsNilWhenFileDoesNotExist(test *testing.T) {
	nonExistentPath := filepath.Join(test.TempDir(), "nonexistent.env")

	loadError := loadEnvironmentFile(nonExistentPath)

	if loadError != nil {
		test.Fatalf("expected nil error, got %v", loadError)
	}
}

func TestLoadEnvironmentFileSetsVariablesFromValidFile(test *testing.T) {
	temporaryDirectory := test.TempDir()
	environmentFilePath := filepath.Join(temporaryDirectory, ".env")
	fileContents := "TEST_ENV_KEY_ONE=value_one\nTEST_ENV_KEY_TWO=value_two\n"
	os.WriteFile(environmentFilePath, []byte(fileContents), 0644)
	test.Cleanup(func() {
		os.Unsetenv("TEST_ENV_KEY_ONE")
		os.Unsetenv("TEST_ENV_KEY_TWO")
	})

	loadError := loadEnvironmentFile(environmentFilePath)

	if loadError != nil {
		test.Fatalf("expected nil error, got %v", loadError)
	}
	if os.Getenv("TEST_ENV_KEY_ONE") != "value_one" {
		test.Fatalf("expected value_one, got %s", os.Getenv("TEST_ENV_KEY_ONE"))
	}
	if os.Getenv("TEST_ENV_KEY_TWO") != "value_two" {
		test.Fatalf("expected value_two, got %s", os.Getenv("TEST_ENV_KEY_TWO"))
	}
}

func TestLoadEnvironmentFileSkipsCommentsAndBlankLines(test *testing.T) {
	temporaryDirectory := test.TempDir()
	environmentFilePath := filepath.Join(temporaryDirectory, ".env")
	fileContents := "# This is a comment\n\nTEST_ENV_COMMENT_KEY=present\n\n# Another comment\n"
	os.WriteFile(environmentFilePath, []byte(fileContents), 0644)
	test.Cleanup(func() {
		os.Unsetenv("TEST_ENV_COMMENT_KEY")
	})

	loadError := loadEnvironmentFile(environmentFilePath)

	if loadError != nil {
		test.Fatalf("expected nil error, got %v", loadError)
	}
	if os.Getenv("TEST_ENV_COMMENT_KEY") != "present" {
		test.Fatalf("expected present, got %s", os.Getenv("TEST_ENV_COMMENT_KEY"))
	}
}

func TestLoadEnvironmentFileStripsDoubleQuotesFromValues(test *testing.T) {
	temporaryDirectory := test.TempDir()
	environmentFilePath := filepath.Join(temporaryDirectory, ".env")
	fileContents := "TEST_ENV_DOUBLE_QUOTED=\"quoted value\"\n"
	os.WriteFile(environmentFilePath, []byte(fileContents), 0644)
	test.Cleanup(func() {
		os.Unsetenv("TEST_ENV_DOUBLE_QUOTED")
	})

	loadError := loadEnvironmentFile(environmentFilePath)

	if loadError != nil {
		test.Fatalf("expected nil error, got %v", loadError)
	}
	if os.Getenv("TEST_ENV_DOUBLE_QUOTED") != "quoted value" {
		test.Fatalf("expected quoted value, got %s", os.Getenv("TEST_ENV_DOUBLE_QUOTED"))
	}
}

func TestLoadEnvironmentFileStripsSingleQuotesFromValues(test *testing.T) {
	temporaryDirectory := test.TempDir()
	environmentFilePath := filepath.Join(temporaryDirectory, ".env")
	fileContents := "TEST_ENV_SINGLE_QUOTED='quoted value'\n"
	os.WriteFile(environmentFilePath, []byte(fileContents), 0644)
	test.Cleanup(func() {
		os.Unsetenv("TEST_ENV_SINGLE_QUOTED")
	})

	loadError := loadEnvironmentFile(environmentFilePath)

	if loadError != nil {
		test.Fatalf("expected nil error, got %v", loadError)
	}
	if os.Getenv("TEST_ENV_SINGLE_QUOTED") != "quoted value" {
		test.Fatalf("expected quoted value, got %s", os.Getenv("TEST_ENV_SINGLE_QUOTED"))
	}
}

func TestLoadEnvironmentFileDoesNotOverrideExistingEnvironmentVariables(test *testing.T) {
	temporaryDirectory := test.TempDir()
	environmentFilePath := filepath.Join(temporaryDirectory, ".env")
	fileContents := "TEST_ENV_EXISTING=file_value\n"
	os.WriteFile(environmentFilePath, []byte(fileContents), 0644)
	os.Setenv("TEST_ENV_EXISTING", "original_value")
	test.Cleanup(func() {
		os.Unsetenv("TEST_ENV_EXISTING")
	})

	loadError := loadEnvironmentFile(environmentFilePath)

	if loadError != nil {
		test.Fatalf("expected nil error, got %v", loadError)
	}
	if os.Getenv("TEST_ENV_EXISTING") != "original_value" {
		test.Fatalf("expected original_value, got %s", os.Getenv("TEST_ENV_EXISTING"))
	}
}

func TestLoadEnvironmentFileReturnsErrorForMalformedLines(test *testing.T) {
	temporaryDirectory := test.TempDir()
	environmentFilePath := filepath.Join(temporaryDirectory, ".env")
	fileContents := "VALID_KEY=valid_value\nthis line has no equals sign\n"
	os.WriteFile(environmentFilePath, []byte(fileContents), 0644)
	test.Cleanup(func() {
		os.Unsetenv("VALID_KEY")
	})

	loadError := loadEnvironmentFile(environmentFilePath)

	if loadError == nil {
		test.Fatal("expected an error for malformed line, got nil")
	}
}
