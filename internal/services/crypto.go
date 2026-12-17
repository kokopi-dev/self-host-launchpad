package services

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"filippo.io/age"
)

const encryptionKeyDirectory = "data/crypto"

var encryptionKeyIDPattern = regexp.MustCompile(`^backup_[A-Za-z0-9][A-Za-z0-9_-]*$`)

type EncryptionKey struct {
	ID        string
	Path      string
	Recipient string
}

type CryptoService struct{}

func NewCryptoService() *CryptoService { return &CryptoService{} }

func (s *CryptoService) CreateEncryptionKey(id string) (EncryptionKey, error) {
	key, err := encryptionKey(id)
	if err != nil {
		return EncryptionKey{}, err
	}
	if err := os.MkdirAll(encryptionKeyDirectory, 0o700); err != nil {
		return EncryptionKey{}, fmt.Errorf("create encryption key directory: %w", err)
	}
	if err := os.Chmod(encryptionKeyDirectory, 0o700); err != nil {
		return EncryptionKey{}, fmt.Errorf("secure encryption key directory: %w", err)
	}

	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		return EncryptionKey{}, fmt.Errorf("generate encryption key: %w", err)
	}
	file, err := os.OpenFile(key.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if os.IsExist(err) {
		return EncryptionKey{}, fmt.Errorf("encryption key already exists")
	}
	if err != nil {
		return EncryptionKey{}, fmt.Errorf("create encryption key: %w", err)
	}
	if _, err := file.WriteString(identity.String() + "\n"); err != nil {
		file.Close()
		os.Remove(key.Path)
		return EncryptionKey{}, fmt.Errorf("write encryption key: %w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(key.Path)
		return EncryptionKey{}, fmt.Errorf("close encryption key: %w", err)
	}

	key.Recipient = identity.Recipient().String()
	return key, nil
}

func (s *CryptoService) DeleteEncryptionKey(id string) error {
	key, err := encryptionKey(id)
	if err != nil {
		return err
	}
	if err := os.Remove(key.Path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("encryption key not found")
		}
		return fmt.Errorf("delete encryption key: %w", err)
	}
	return nil
}

func (s *CryptoService) EncryptFile(sourcePath, encryptedPath, keyID string) error {
	identity, err := s.loadEncryptionKey(keyID)
	if err != nil {
		return err
	}
	return transformFile(sourcePath, encryptedPath, func(source io.Reader, destination io.Writer) error {
		writer, err := age.Encrypt(destination, identity.Recipient())
		if err != nil {
			return fmt.Errorf("initialize encryption: %w", err)
		}
		if _, err := io.Copy(writer, source); err != nil {
			writer.Close()
			return fmt.Errorf("encrypt file: %w", err)
		}
		if err := writer.Close(); err != nil {
			return fmt.Errorf("finalize encryption: %w", err)
		}
		return nil
	})
}

func (s *CryptoService) DecryptFile(encryptedPath, outputPath, keyID string) error {
	identity, err := s.loadEncryptionKey(keyID)
	if err != nil {
		return err
	}
	return transformFile(encryptedPath, outputPath, func(source io.Reader, destination io.Writer) error {
		reader, err := age.Decrypt(source, identity)
		if err != nil {
			return fmt.Errorf("initialize decryption: %w", err)
		}
		if _, err := io.Copy(destination, reader); err != nil {
			return fmt.Errorf("decrypt file: %w", err)
		}
		return nil
	})
}

func (s *CryptoService) loadEncryptionKey(id string) (*age.HybridIdentity, error) {
	key, err := encryptionKey(id)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(key.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("encryption key not found")
		}
		return nil, fmt.Errorf("check encryption key: %w", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("encryption key permissions must be 0600")
	}
	contents, err := os.ReadFile(key.Path)
	if err != nil {
		return nil, fmt.Errorf("read encryption key: %w", err)
	}
	identity, err := age.ParseHybridIdentity(strings.TrimSpace(string(contents)))
	if err != nil {
		return nil, fmt.Errorf("parse encryption key: %w", err)
	}
	return identity, nil
}

func encryptionKey(id string) (EncryptionKey, error) {
	id = strings.TrimSpace(id)
	if !encryptionKeyIDPattern.MatchString(id) {
		return EncryptionKey{}, fmt.Errorf("encryption key id must start with backup_ and contain only letters, numbers, underscores, or hyphens")
	}
	return EncryptionKey{ID: id, Path: filepath.Join(encryptionKeyDirectory, id+".key")}, nil
}

func transformFile(sourcePath, outputPath string, transform func(io.Reader, io.Writer) error) (err error) {
	sourcePath, err = filepath.Abs(sourcePath)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}
	outputPath, err = filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}
	if sourcePath == outputPath {
		return fmt.Errorf("source and output paths must differ")
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("open source file: %w", err)
	}
	defer source.Close()

	temporary, err := os.CreateTemp(filepath.Dir(outputPath), "."+filepath.Base(outputPath)+"-*")
	if err != nil {
		return fmt.Errorf("create temporary output: %w", err)
	}
	temporaryPath := temporary.Name()
	defer func() {
		temporary.Close()
		if err != nil {
			os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return fmt.Errorf("secure temporary output: %w", err)
	}
	if err := transform(source, temporary); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary output: %w", err)
	}
	if err := os.Rename(temporaryPath, outputPath); err != nil {
		return fmt.Errorf("replace output file: %w", err)
	}
	return nil
}
