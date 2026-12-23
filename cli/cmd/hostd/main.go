package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type CLIConfig struct {
	ControlPlaneURL string `json:"control_plane_url"`
	Token           string `json:"token"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".hostd", "config.json"), nil
}

func loadConfig() (*CLIConfig, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("not logged in, run 'hostd login' first")
	}
	cfg := &CLIConfig{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func saveConfig(cfg *CLIConfig) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func apiRequest(cfg *CLIConfig, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, cfg.ControlPlaneURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
	}
	client := &http.Client{}
	return client.Do(req)
}

func cmdLogin(args []string) {
	if len(args) < 2 {
		fmt.Println("usage: hostd login <control-plane-url> <token>")
		os.Exit(1)
	}
	cfg := &CLIConfig{ControlPlaneURL: args[0], Token: args[1]}
	if err := saveConfig(cfg); err != nil {
		fmt.Println("failed to save config:", err)
		os.Exit(1)
	}
	fmt.Println("logged in to", cfg.ControlPlaneURL)
}

func cmdServers(args []string) {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	resp, err := apiRequest(cfg, http.MethodGet, "/api/v1/servers", nil)
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	io.Copy(os.Stdout, resp.Body)
	fmt.Println()
}

func cmdDeploy(args []string) {
	fs := flag.NewFlagSet("deploy", flag.ExitOnError)
	repoURL := fs.String("repo", "", "git repository URL")
	ref := fs.String("ref", "main", "git branch or tag")
	serverID := fs.String("server", "", "target server id")
	fs.Parse(args)

	if *repoURL == "" || *serverID == "" {
		fmt.Println("usage: hostd deploy --repo <url> --server <id> [--ref <branch>]")
		os.Exit(1)
	}

	cfg, err := loadConfig()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	payload := map[string]string{
		"repo_url":  *repoURL,
		"git_ref":   *ref,
		"server_id": *serverID,
	}
	body, _ := json.Marshal(payload)

	resp, err := apiRequest(cfg, http.MethodPost, "/api/v1/deployments", bytes.NewReader(body))
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	io.Copy(os.Stdout, resp.Body)
	fmt.Println()
}

func cmdLogs(args []string) {
	if len(args) < 1 {
		fmt.Println("usage: hostd logs <deployment-id>")
		os.Exit(1)
	}
	cfg, err := loadConfig()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	resp, err := apiRequest(cfg, http.MethodGet, "/api/v1/deployments/"+args[0]+"/logs", nil)
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			fmt.Print(line)
		}
		if err != nil {
			break
		}
	}
}

func cmdStatus(args []string) {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	resp, err := apiRequest(cfg, http.MethodGet, "/api/v1/status", nil)
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	io.Copy(os.Stdout, resp.Body)
	fmt.Println()
}

func printUsage() {
	fmt.Println("HOSTD CLI")
	fmt.Println("usage: hostd <command> [arguments]")
	fmt.Println("commands:")
	fmt.Println("  login <control-plane-url> <token>")
	fmt.Println("  servers")
	fmt.Println("  deploy --repo <url> --server <id> [--ref <branch>]")
	fmt.Println("  logs <deployment-id>")
	fmt.Println("  status")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "login":
		cmdLogin(args)
	case "servers":
		cmdServers(args)
	case "deploy":
		cmdDeploy(args)
	case "logs":
		cmdLogs(args)
	case "status":
		cmdStatus(args)
	default:
		printUsage()
		os.Exit(1)
	}
}
