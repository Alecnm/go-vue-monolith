package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

const version = "1.0.0"

// ProjectConfig holds the configuration for a new project
type ProjectConfig struct {
	ProjectName     string
	ModuleName      string
	DatabaseType    string
	IncludeAuth     bool
	IncludeExamples bool
	OutputDir       string
	Description     string
	Author          string
}

var rootCmd = &cobra.Command{
	Use:     "go-vue-generator",
	Short:   "Generate new projects using the Go-Vue framework",
	Long:    `A CLI tool to create new full-stack applications using the Go-Vue framework template.`,
	Version: version,
}

var generateCmd = &cobra.Command{
	Use:   "generate [project-name]",
	Short: "Generate a new project",
	Long:  `Generate a new Go-Vue framework project with customizable options.`,
	Args:  cobra.MaximumNArgs(1),
	Run:   generateProject,
}

var (
	outputDir       string
	databaseType    string
	moduleName      string
	includeAuth     bool
	includeExamples bool
	interactive     bool
	description     string
	author          string
)

func init() {
	generateCmd.Flags().StringVarP(&outputDir, "output", "o", ".", "Output directory for the new project")
	generateCmd.Flags().StringVarP(&databaseType, "database", "d", "sqlite", "Database type (sqlite, postgres, mysql)")
	generateCmd.Flags().StringVarP(&moduleName, "module", "m", "", "Go module name (e.g., github.com/user/project)")
	generateCmd.Flags().BoolVarP(&includeAuth, "auth", "a", true, "Include authentication system")
	generateCmd.Flags().BoolVarP(&includeExamples, "examples", "e", true, "Include example entities and handlers")
	generateCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Interactive mode")
	generateCmd.Flags().StringVar(&description, "description", "", "Project description")
	generateCmd.Flags().StringVar(&author, "author", "", "Project author")

	rootCmd.AddCommand(generateCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func generateProject(cmd *cobra.Command, args []string) {
	var projectName string
	if len(args) > 0 {
		projectName = args[0]
	}

	config := &ProjectConfig{
		ProjectName:     projectName,
		ModuleName:      moduleName,
		DatabaseType:    databaseType,
		IncludeAuth:     includeAuth,
		IncludeExamples: includeExamples,
		OutputDir:       outputDir,
		Description:     description,
		Author:          author,
	}

	if interactive || projectName == "" {
		err := runInteractiveMode(config)
		if err != nil {
			log.Fatalf("Error in interactive mode: %v", err)
		}
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Generate project
	if err := generateProjectStructure(config); err != nil {
		log.Fatalf("Error generating project: %v", err)
	}

	fmt.Printf("✅ Successfully generated project '%s' in %s\n", config.ProjectName, filepath.Join(config.OutputDir, config.ProjectName))
	fmt.Println("\nNext steps:")
	fmt.Printf("  cd %s\n", filepath.Join(config.OutputDir, config.ProjectName))
	fmt.Println("  go mod tidy")
	fmt.Println("  go run ./cmd/server/main.go")
}

func runInteractiveMode(config *ProjectConfig) error {
	reader := bufio.NewReader(os.Stdin)

	// Project name
	if config.ProjectName == "" {
		fmt.Print("Enter project name: ")
		projectName, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		config.ProjectName = strings.TrimSpace(projectName)
	}

	// Module name
	if config.ModuleName == "" {
		fmt.Printf("Enter Go module name (e.g., github.com/user/%s): ", config.ProjectName)
		moduleName, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		moduleName = strings.TrimSpace(moduleName)
		if moduleName == "" {
			config.ModuleName = config.ProjectName
		} else {
			config.ModuleName = moduleName
		}
	}

	// Database type
	fmt.Print("Enter database type (sqlite/postgres/mysql) [sqlite]: ")
	dbType, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	dbType = strings.TrimSpace(dbType)
	if dbType == "" {
		config.DatabaseType = "sqlite"
	} else {
		config.DatabaseType = dbType
	}

	// Description
	if config.Description == "" {
		fmt.Print("Enter project description (optional): ")
		description, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		config.Description = strings.TrimSpace(description)
	}

	// Author
	if config.Author == "" {
		fmt.Print("Enter author name (optional): ")
		author, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		config.Author = strings.TrimSpace(author)
	}

	// Include auth
	fmt.Print("Include authentication system? (Y/n) [Y]: ")
	includeAuth, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	includeAuth = strings.TrimSpace(strings.ToLower(includeAuth))
	config.IncludeAuth = includeAuth != "n" && includeAuth != "no"

	// Include examples
	fmt.Print("Include example entities and handlers? (Y/n) [Y]: ")
	includeExamples, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	includeExamples = strings.TrimSpace(strings.ToLower(includeExamples))
	config.IncludeExamples = includeExamples != "n" && includeExamples != "no"

	return nil
}

func validateConfig(config *ProjectConfig) error {
	if config.ProjectName == "" {
		return fmt.Errorf("project name is required")
	}

	if config.ModuleName == "" {
		config.ModuleName = config.ProjectName
	}

	validDBTypes := map[string]bool{
		"sqlite":   true,
		"postgres": true,
		"mysql":    true,
	}

	if !validDBTypes[config.DatabaseType] {
		return fmt.Errorf("invalid database type: %s (must be sqlite, postgres, or mysql)", config.DatabaseType)
	}

	return nil
}

func generateProjectStructure(config *ProjectConfig) error {
	projectPath := filepath.Join(config.OutputDir, config.ProjectName)

	// Create directory structure
	dirs := []string{
		"cmd/server",
		"internal/auth",
		"internal/config",
		"internal/database",
		"internal/handlers",
		"internal/middleware",
		"internal/models",
		"internal/response",
		"internal/services",
		"internal/testutils",
		"tests/integration",
		"web/src/components",
		"web/src/stores",
		"web/src/types",
		"web/static/assets",
		"scripts",
		"bin",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(projectPath, dir), 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Generate files from templates
	files := []FileTemplate{
		{Path: "go.mod", Template: goModTemplate},
		{Path: ".env.example", Template: envExampleTemplate},
		{Path: "README.md", Template: readmeTemplate},
		{Path: "Makefile", Template: makefileTemplate},
		{Path: "docker-compose.yml", Template: dockerComposeTemplate},
		{Path: "Dockerfile", Template: dockerfileTemplate},
		{Path: "cmd/server/main.go", Template: mainTemplate},
		{Path: "internal/config/config.go", Template: configTemplate},
		{Path: "internal/database/database.go", Template: databaseTemplate},
		{Path: "internal/models/models.go", Template: modelsTemplate},
		{Path: "internal/response/response.go", Template: responseTemplate},
		{Path: "internal/middleware/cors.go", Template: corsMiddlewareTemplate},
		{Path: "web/package.json", Template: packageJSONTemplate},
		{Path: "web/vite.config.js", Template: viteConfigTemplate},
		{Path: "web/index.html", Template: indexHTMLTemplate},
		{Path: "web/src/main.js", Template: mainJSTemplate},
		{Path: "web/src/App.vue", Template: appVueTemplate},
	}

	if config.IncludeAuth {
		files = append(files, FileTemplate{Path: "internal/auth/auth.go", Template: authTemplate})
		files = append(files, FileTemplate{Path: "internal/middleware/auth.go", Template: authMiddlewareTemplate})
		files = append(files, FileTemplate{Path: "internal/handlers/auth_handler.go", Template: authHandlerTemplate})
		files = append(files, FileTemplate{Path: "web/src/components/Login.vue", Template: loginVueTemplate})
		files = append(files, FileTemplate{Path: "web/src/stores/auth.js", Template: authStoreTemplate})
	}

	if config.IncludeExamples {
		files = append(files, FileTemplate{Path: "internal/services/example_service.go", Template: exampleServiceTemplate})
		files = append(files, FileTemplate{Path: "internal/handlers/example_handler.go", Template: exampleHandlerTemplate})
		files = append(files, FileTemplate{Path: "web/src/components/Examples.vue", Template: examplesVueTemplate})
	}

	// Generate each file
	for _, file := range files {
		if err := generateFile(filepath.Join(projectPath, file.Path), file.Template, config); err != nil {
			return fmt.Errorf("failed to generate file %s: %w", file.Path, err)
		}
	}

	return nil
}

type FileTemplate struct {
	Path     string
	Template string
}

func generateFile(filePath, templateStr string, config *ProjectConfig) error {
	tmpl, err := template.New("file").Parse(templateStr)
	if err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	return tmpl.Execute(file, config)
}