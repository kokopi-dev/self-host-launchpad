package services

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const sshKeyDirectory = "data/ssh"

var sshKeyIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

type SSHKeyService struct {
	commands CommandService
}

type SSHKeyRequest struct {
	ID      string
	Comment string
}

type SSHKeyResult struct {
	Success        bool
	Error          string
	Output         string
	PrivateKeyPath string
	PublicKeyPath  string
	PublicKey      string
}

func NewSSHKeyService(commands CommandService) *SSHKeyService {
	return &SSHKeyService{commands: commands}
}

func (s *SSHKeyService) Read(id string) SSHKeyResult {
	id = strings.TrimSpace(id)
	if !sshKeyIDPattern.MatchString(id) {
		return SSHKeyResult{Error: "SSH key id must contain only letters, numbers, underscores, or hyphens"}
	}

	privateKeyPath := filepath.Join(sshKeyDirectory, id)
	publicKeyPath := privateKeyPath + ".pub"
	result := SSHKeyResult{PrivateKeyPath: privateKeyPath, PublicKeyPath: publicKeyPath}
	if _, err := os.Stat(privateKeyPath); os.IsNotExist(err) {
		return result
	} else if err != nil {
		result.Error = fmt.Sprintf("check SSH key: %v", err)
		return result
	}
	publicKey, err := os.ReadFile(publicKeyPath)
	if os.IsNotExist(err) {
		result.Error = "SSH public key not found"
		return result
	} else if err != nil {
		result.Error = fmt.Sprintf("read SSH public key: %v", err)
		return result
	}
	result.Success = true
	result.PublicKey = strings.TrimSpace(string(publicKey))
	return result
}

func (s *SSHKeyService) Create(ctx context.Context, request SSHKeyRequest) SSHKeyResult {
	id := strings.TrimSpace(request.ID)
	if !sshKeyIDPattern.MatchString(id) {
		return SSHKeyResult{Error: "SSH key id must contain only letters, numbers, underscores, or hyphens"}
	}

	privateKeyPath := filepath.Join(sshKeyDirectory, id)
	publicKeyPath := privateKeyPath + ".pub"
	result := SSHKeyResult{
		PrivateKeyPath: privateKeyPath,
		PublicKeyPath:  publicKeyPath,
	}
	if err := os.MkdirAll(sshKeyDirectory, 0o700); err != nil {
		result.Error = fmt.Sprintf("create SSH key directory: %v", err)
		return result
	}
	if err := os.Chmod(sshKeyDirectory, 0o700); err != nil {
		result.Error = fmt.Sprintf("secure SSH key directory: %v", err)
		return result
	}
	if _, err := os.Lstat(privateKeyPath); err == nil {
		result.Error = "SSH key already exists"
		return result
	} else if !os.IsNotExist(err) {
		result.Error = fmt.Sprintf("check SSH key: %v", err)
		return result
	}
	if _, err := os.Lstat(publicKeyPath); err == nil {
		result.Error = "SSH public key already exists"
		return result
	} else if !os.IsNotExist(err) {
		result.Error = fmt.Sprintf("check SSH public key: %v", err)
		return result
	}

	comment := strings.TrimSpace(request.Comment)
	if comment == "" {
		comment = "launchpad:" + id
	}
	command := s.commands.CreateBackup(ctx, BackupCommand{
		Executable: "ssh-keygen",
		Args: []string{
			"-q",
			"-t", "ed25519",
			"-f", privateKeyPath,
			"-N", "",
			"-C", comment,
		},
	})
	result.Output = command.Output
	if !command.Success {
		result.Error = command.Error
		return result
	}

	publicKey, err := os.ReadFile(publicKeyPath)
	if err != nil {
		result.Error = fmt.Sprintf("read SSH public key: %v", err)
		return result
	}
	result.Success = true
	result.PublicKey = strings.TrimSpace(string(publicKey))
	return result
}
