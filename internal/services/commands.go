package services

import (
	"context"
	"os/exec"
	"strings"
)

type CommandService struct{}

type BackupCommand struct {
	Executable          string
	Args                []string
	DestinationFilepath string
	Filename            string
}

type BackupResult struct {
	Success             bool
	Output              string
	Error               string
	DestinationFilepath string
	Filename            string
}

func (CommandService) CreateBackup(ctx context.Context, command BackupCommand) BackupResult {
	result := BackupResult{
		DestinationFilepath: strings.TrimSpace(command.DestinationFilepath),
		Filename:            strings.TrimSpace(command.Filename),
	}
	command.Executable = strings.TrimSpace(command.Executable)
	if command.Executable == "" {
		result.Error = "backup command executable is required"
		return result
	}

	output, err := exec.CommandContext(ctx, command.Executable, command.Args...).CombinedOutput()
	result.Output = string(output)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Success = true
	return result
}
