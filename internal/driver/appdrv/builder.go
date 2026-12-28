package appdrv

import (
	"errors"
	"fmt"
	"os/exec"
)

// BuildApp compiles or prepares an application inside workDir for Node.js, Go, or Rust.
func BuildApp(runtime, workDir, outputName string) (string, error) {
	if workDir == "" {
		return "", errors.New("work_dir is required")
	}
	switch runtime {
	case "nodejs":
		cmd := exec.Command("npm", "install", "--omit=dev")
		cmd.Dir = workDir
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("npm install: %s: %w", string(out), err)
		}
		return "npm start", nil

	case "go":
		if outputName == "" {
			outputName = "app"
		}
		cmd := exec.Command("go", "build", "-o", outputName, ".")
		cmd.Dir = workDir
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("go build: %s: %w", string(out), err)
		}
		return workDir + "/" + outputName, nil

	case "rust":
		if outputName == "" {
			outputName = "app"
		}
		cmd := exec.Command("cargo", "build", "--release")
		cmd.Dir = workDir
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("cargo build: %s: %w", string(out), err)
		}
		return workDir + "/target/release/" + outputName, nil

	default:
		return "", fmt.Errorf("unsupported runtime: %s", runtime)
	}
}
