// Package main contains the CLI entry point and composition wiring.
package main

import (
	"fmt"
	"os"
	"strings"

	"my-go-project/config"
	"my-go-project/internal/domain"
	"my-go-project/internal/repository"
	"my-go-project/internal/service"
)

func main() {
	cfg := config.Load()
	req, err := parseArgs(os.Args[1:], cfg)
	if err != nil {
		fmt.Println("Error")
		return
	}

	repo := repository.NewTextArtRepository()
	svc := service.NewArtService(repo)
	res, err := svc.Execute(req)
	if err != nil {
		fmt.Println("Error")
		return
	}
	fmt.Println(res.Output)
}

func parseArgs(args []string, cfg config.Config) (domain.Request, error) {
	req := domain.Request{Mode: cfg.DefaultMode}
	if len(args) == 0 {
		return req, fmt.Errorf("missing input")
	}

	var inputParts []string
	for _, a := range args {
		switch a {
		case "--encode", "-e":
			req.Mode = domain.ModeEncode
		case "--multiline", "-m":
			req.MultiLine = true
		default:
			inputParts = append(inputParts, a)
		}
	}
	if len(inputParts) == 0 {
		return req, fmt.Errorf("missing input")
	}
	// Support literal \n for multiline mode from shell-friendly input.
	req.Input = strings.Join(inputParts, " ")
	return req, nil
}
