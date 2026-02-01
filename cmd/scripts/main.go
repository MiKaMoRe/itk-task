package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	migrationsDir = "internal/db/migrations"
	seedsDir      = "internal/db/seeds"
)

type Config struct {
	Host     string
	User     string
	Password string
	DBName   string
	Port     string
}

var (
	TestEnvPath = "config.env.test"
	DevEnvPath  = "config.env"
)

func envLoad(path string) {
	if err := godotenv.Load(path); err != nil {
		log.Fatalf("Warning: Error loading %s file: %s", path, err.Error())
	}
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "migration":
		envLoad(DevEnvPath)
		if err := handleMigration(); err != nil {
			log.Fatalf("Migration error: %v", err)
		}
	case "seeds":
		envLoad(DevEnvPath)
		if err := handleSeeds(); err != nil {
			log.Fatalf("Seeds error: %v", err)
		}
	case "test":
		envLoad(TestEnvPath)
		if err := handleTest(); err != nil {
			log.Fatalf("Test error: %v", err)
		}
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	help := `
Usage: go run cmd/scripts/main.go <command> <action> [options]

Commands:
  migration    Manage database migrations
  seeds        Manage database seeds
	test         Run tests

Actions:
	test:
		run              Run tests
	seeds:
		create <name>    Create a new seed file
  	up               Apply seeds
  	down             Rollback seeds

	migrations:
  	create <name>    Create a new migration file
  	up               Apply migrations
  	down             Rollback migrations

Options:
  -dir <path>      Custom directory path

Examples:
	go run cmd/scripts/main.go migration create add_users_table
	go run cmd/scripts/main.go migration up
	go run cmd/scripts/main.go seeds create initial_data
	go run cmd/scripts/main.go seeds up -dir custom/seeds
`
	fmt.Println(help)
}

func loadConfig() (*Config, error) {
	required := []string{"POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_PORT"}
	for _, key := range required {
		if os.Getenv(key) == "" {
			return nil, fmt.Errorf("missing required environment variable: %s", key)
		}
	}

	return &Config{
		Host:     "localhost",
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		DBName:   os.Getenv("POSTGRES_DB"),
		Port:     os.Getenv("POSTGRES_PORT"),
	}, nil
}

func handleTest() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("test action required (run)")
	}

	config, err := loadConfig()
	if err != nil {
		return err
	}
	fmt.Println(config)
	action := os.Args[2]

	if action == "run" {
		cmd := exec.Command("docker", "compose", "-f", "docker-compose.test.yml", "down", "-v")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to stop containers: %w", err)
		}

		cmd = exec.Command("docker", "compose", "-f", "docker-compose.test.yml", "up", "-d", "--force-recreate", "-V")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to start containers: %w", err)
		}

		// Wait for containers to be healthy
		fmt.Println("Waiting for containers to be healthy...")
		if err := waitForHealthy("docker-compose.test.yml"); err != nil {
			return fmt.Errorf("containers failed to become healthy: %w", err)
		}

		cmd = exec.Command("goose", "-dir", migrationsDir, "postgres", config.DSN(), "up")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to run migrations: %w", err)
		}

		// Run tests
		fmt.Println("Running tests...")
		testCmd := exec.Command("go", "test", "-v", "./...")
		testCmd.Stdout = os.Stdout
		testCmd.Stderr = os.Stderr
		if err := testCmd.Run(); err != nil {
			return fmt.Errorf("tests failed: %w", err)
		}
	}
	return nil
}

func waitForHealthy(composeFile string) error {
	timeout := time.After(2 * time.Minute)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return fmt.Errorf("timeout waiting for containers to be healthy")
		case <-ticker.C:
			cmd := exec.Command("docker", "compose", "-f", composeFile, "ps", "--format", "json")
			output, err := cmd.Output()
			if err != nil {
				continue
			}

			if allHealthy(output) {
				fmt.Println("All containers are healthy!")
				return nil
			}
		}
	}
}

func allHealthy(jsonOutput []byte) bool {
	// Parse each line as a separate JSON object
	lines := strings.Split(strings.TrimSpace(string(jsonOutput)), "\n")
	if len(lines) == 0 {
		return false
	}

	for _, line := range lines {
		var container struct {
			Health string `json:"Health"`
		}
		if err := json.Unmarshal([]byte(line), &container); err != nil {
			return false
		}

		// If health check is defined, it must be "healthy"
		// If no health check, Health will be empty string (which is OK)
		if container.Health != "" && container.Health != "healthy" {
			return false
		}
	}
	return true
}

func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		c.Host, c.User, c.Password, c.DBName, c.Port)
}

func handleMigration() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("migration action required (create, up, down)")
	}

	action := os.Args[2]
	flags := flag.NewFlagSet("migration", flag.ExitOnError)
	dir := flags.String("dir", migrationsDir, "Migrations directory")

	argsToProcess := os.Args[3:]
	if action == "create" && len(os.Args) > 3 {
		for i, arg := range os.Args[3:] {
			if arg == "-dir" {
				argsToProcess = os.Args[3+i:]
				break
			}
		}
	}

	if err := flags.Parse(argsToProcess); err != nil {
		return err
	}

	config, err := loadConfig()
	if err != nil {
		return err
	}

	return executeAction(action, *dir, config.DSN())
}

func handleSeeds() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("seeds action required (create, up, down)")
	}

	action := os.Args[2]
	flags := flag.NewFlagSet("seeds", flag.ExitOnError)
	dir := flags.String("dir", seedsDir, "Seeds directory")

	argsToProcess := os.Args[3:]
	if action == "create" && len(os.Args) > 3 {
		for i, arg := range os.Args[3:] {
			if arg == "-dir" {
				argsToProcess = os.Args[3+i:]
				break
			}
		}
	}

	if err := flags.Parse(argsToProcess); err != nil {
		return err
	}

	config, err := loadConfig()
	if err != nil {
		return err
	}

	return executeAction(action, *dir, config.DSN())
}

func executeAction(action, dir, dsn string) error {
	switch action {
	case "create":
		if len(os.Args) < 4 {
			return fmt.Errorf("name required for create action")
		}
		name := os.Args[3]
		fmt.Printf("Creating %s...\n", name)
		cmd := exec.Command("goose", "-dir", dir, "create", name, "sql")
		return runCommand(cmd)

	case "up":
		fmt.Println("Applying changes...")
		cmd := exec.Command("goose", "-dir", dir, "postgres", dsn, "up")
		return runCommand(cmd)

	case "down":
		fmt.Println("Rolling back...")
		cmd := exec.Command("goose", "-dir", dir, "postgres", dsn, "down")
		return runCommand(cmd)

	default:
		return fmt.Errorf("unknown action: %s (valid actions: create, up, down)", action)
	}
}

func runCommand(cmd *exec.Cmd) error {
	output, err := cmd.CombinedOutput()
	fmt.Print(string(output))
	if err != nil {
		return fmt.Errorf("command failed: %w", err)
	}
	return nil
}
