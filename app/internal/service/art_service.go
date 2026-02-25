// Package service contains the application use cases and business rules.
package service

import (
	"fmt"
	"strings"

	"my-go-project/internal/domain"
	"my-go-project/internal/repository"
)

// ArtService coordinates validation and use-case execution.
type ArtService struct {
	repo repository.ArtRepository
}

// NewArtService creates a service with repository dependency injection.
func NewArtService(repo repository.ArtRepository) *ArtService { return &ArtService{repo: repo} }

// Execute validates request and runs one use case.
func (s *ArtService) Execute(req domain.Request) (domain.Result, error) {
	if strings.Contains(req.Input, "[") && strings.Count(req.Input, "[") != strings.Count(req.Input, "]") {
		return domain.Result{}, domain.NewValidationError("unbalanced brackets")
	}

	if req.MultiLine {
		return s.executeMultiLine(req)
	}

	out, err := s.executeSingle(req.Mode, req.Input)
	if err != nil {
		return domain.Result{}, err
	}
	return domain.Result{Output: out}, nil
}

func (s *ArtService) executeMultiLine(req domain.Request) (domain.Result, error) {
	lines := strings.Split(req.Input, "\\n")
	outs := make([]string, 0, len(lines))
	for _, line := range lines {
		out, err := s.executeSingle(req.Mode, line)
		if err != nil {
			return domain.Result{}, err
		}
		outs = append(outs, out)
	}
	return domain.Result{Output: strings.Join(outs, "\n")}, nil
}

func (s *ArtService) executeSingle(mode domain.Mode, input string) (string, error) {
	switch mode {
	case domain.ModeDecode:
		return s.repo.Decode(input)
	case domain.ModeEncode:
		return s.repo.Encode(input)
	default:
		return "", fmt.Errorf("unsupported mode: %s", mode)
	}
}
