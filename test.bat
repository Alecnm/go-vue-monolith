@echo off
REM Test runner for Go Vue Framework on Windows

if "%1"=="" goto help
if "%1"=="test" goto test
if "%1"=="test-unit" goto test-unit
if "%1"=="test-integration" goto test-integration
if "%1"=="test-coverage" goto test-coverage
if "%1"=="test-verbose" goto test-verbose
if "%1"=="test-ci" goto test-ci
if "%1"=="test-race" goto test-race
if "%1"=="benchmark" goto benchmark
if "%1"=="coverage" goto coverage
if "%1"=="clean" goto clean
if "%1"=="build" goto build
if "%1"=="dev" goto dev
if "%1"=="help" goto help
goto help

:test
echo Running all tests...
go test ./...
goto end

:test-unit
echo Running unit tests...
go test ./internal/...
goto end

:test-integration
echo Running integration tests...
go test ./tests/integration/...
goto end

:test-coverage
echo Running tests with coverage...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
echo Coverage report generated: coverage.html
goto end

:test-verbose
echo Running tests with verbose output...
go test -v ./...
goto end

:test-ci
echo Running tests for CI...
go test -race -covermode=atomic -coverprofile=coverage.out ./...
goto end

:test-race
echo Running tests with race detection...
go test -race ./...
goto end

:benchmark
echo Running benchmark tests...
go test -bench=. ./...
goto end

:coverage
echo Showing test coverage...
go test -cover ./...
goto end

:clean
echo Cleaning test artifacts...
if exist coverage.out del coverage.out
if exist coverage.html del coverage.html
goto end

:build
echo Building application...
go build -o .\bin\go-vue-framework.exe .\cmd\server\main.go
goto end

:dev
echo Running in development mode...
go run .\cmd\server\main.go
goto end

:help
echo Available commands:
echo   test              - Run all tests
echo   test-unit         - Run unit tests only
echo   test-integration  - Run integration tests only
echo   test-coverage     - Run tests with coverage report
echo   test-verbose      - Run tests with verbose output
echo   test-ci           - Run tests for CI with race detection
echo   test-race         - Run tests with race detection
echo   benchmark         - Run benchmark tests
echo   coverage          - Show test coverage in terminal
echo   clean             - Clean test artifacts
echo   build             - Build the application
echo   dev               - Run in development mode
echo   help              - Show this help message
echo.
echo Usage: test.bat [command]
echo Example: test.bat test-coverage
goto end

:end