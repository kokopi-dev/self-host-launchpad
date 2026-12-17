package services

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"regexp"
	"sort"
	"strings"

	"self-host-launchpad/internal/constants/json_models"
)

const MaxInternalBackupDestinations = 5

var (
	ErrInvalidInternalBackupDestinationPath = errors.New("invalid internal backup destination path")
	tailscaleIPv6Prefix                     = netip.MustParsePrefix("fd7a:115c:a1e0::/48")
	backupIDPattern                         = regexp.MustCompile(`^backup_[A-Za-z0-9][A-Za-z0-9_-]*$`)
)

type BackupService struct {
	apps              *AppsService
	DestinationsSetup DestinationSetup
}

type DestinationSetup struct {
	service *BackupService
}

type BackupDestinationsDTO struct {
	Internal []InternalBackupDestinationDTO
	External *ExternalBackupDestinationDTO
}

type InternalBackupDestinationDTO struct {
	ID              string
	DestinationPath string
}

type ExternalBackupDestinationDTO struct {
	ID              string
	DestinationPath string
	TailscaleIP     string
	User            string
	SSHKeyPath      string
	Port            uint16
}

func NewBackupService(apps *AppsService) *BackupService {
	service := &BackupService{apps: apps}
	service.DestinationsSetup.service = service
	return service
}

func (s *DestinationSetup) SaveInternal(id string, destination json_models.InternalBackupDestination) error {
	if !backupIDPattern.MatchString(id) {
		return fmt.Errorf("internal backup destination id is invalid")
	}
	destination.DestinationPath = strings.TrimSpace(destination.DestinationPath)
	if destination.DestinationPath != "" {
		info, err := os.Stat(destination.DestinationPath)
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: does not exist", ErrInvalidInternalBackupDestinationPath)
		}
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidInternalBackupDestinationPath, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%w: must be a directory", ErrInvalidInternalBackupDestinationPath)
		}
	}
	return s.service.apps.UpdateBackups(func(backups *json_models.BackupModel) error {
		if destination.DestinationPath == "" {
			delete(backups.Internal, id)
			return nil
		}
		if _, exists := backups.Internal[id]; !exists && len(backups.Internal) >= MaxInternalBackupDestinations {
			return fmt.Errorf("maximum of %d internal backup destinations", MaxInternalBackupDestinations)
		}
		if backups.Internal == nil {
			backups.Internal = make(map[string]json_models.InternalBackupDestination)
		}
		backups.Internal[id] = destination
		return nil
	})
}

func (s *DestinationSetup) DeleteInternal(id string) error {
	if !backupIDPattern.MatchString(id) {
		return fmt.Errorf("internal backup destination id is invalid")
	}
	return s.service.apps.UpdateBackups(func(backups *json_models.BackupModel) error {
		delete(backups.Internal, id)
		return nil
	})
}

func (s *DestinationSetup) SaveExternal(id string, destination json_models.ExternalBackupDestination) error {
	if !backupIDPattern.MatchString(id) {
		return fmt.Errorf("external backup destination id is invalid")
	}
	destination, err := normalizeExternalDestination(destination)
	if err != nil {
		return err
	}
	return s.service.apps.UpdateBackups(func(backups *json_models.BackupModel) error {
		if _, exists := backups.External[id]; !exists && len(backups.External) != 0 {
			return fmt.Errorf("external backup destination already exists")
		}
		if backups.External == nil {
			backups.External = make(map[string]json_models.ExternalBackupDestination)
		}
		backups.External[id] = destination
		return nil
	})
}

func (s *DestinationSetup) Read() (BackupDestinationsDTO, error) {
	config, err := s.service.apps.LoadJson()
	if err != nil {
		return BackupDestinationsDTO{}, err
	}
	result := BackupDestinationsDTO{}
	for id, destination := range config.Backups.Internal {
		result.Internal = append(result.Internal, InternalBackupDestinationDTO{ID: id, DestinationPath: destination.DestinationPath})
	}
	sort.Slice(result.Internal, func(i, j int) bool { return result.Internal[i].ID < result.Internal[j].ID })
	for id, destination := range config.Backups.External {
		if result.External != nil {
			return BackupDestinationsDTO{}, fmt.Errorf("multiple external backup destinations are not supported")
		}
		result.External = &ExternalBackupDestinationDTO{
			ID:              id,
			DestinationPath: destination.DestinationPath,
			TailscaleIP:     destination.TailscaleIP,
			User:            destination.User,
			SSHKeyPath:      destination.SSHKeyPath,
			Port:            destination.Port,
		}
	}
	return result, nil
}

func normalizeExternalDestination(destination json_models.ExternalBackupDestination) (json_models.ExternalBackupDestination, error) {
	destination.DestinationPath = strings.TrimSpace(destination.DestinationPath)
	destination.TailscaleIP = strings.TrimSpace(destination.TailscaleIP)
	destination.User = strings.TrimSpace(destination.User)
	destination.SSHKeyPath = strings.TrimSpace(destination.SSHKeyPath)
	if destination.DestinationPath == "" || destination.TailscaleIP == "" || destination.User == "" || destination.SSHKeyPath == "" || destination.Port == 0 {
		return json_models.ExternalBackupDestination{}, fmt.Errorf("external backup destination requires path, Tailscale IP, user, SSH key path, and port")
	}
	ip, err := netip.ParseAddr(destination.TailscaleIP)
	if err != nil || !isTailscaleIP(ip) {
		return json_models.ExternalBackupDestination{}, fmt.Errorf("external backup destination requires a Tailscale IP")
	}
	return destination, nil
}

func isTailscaleIP(ip netip.Addr) bool {
	if ip.Is4() {
		value := ip.As4()
		return value[0] == 100 && value[1] >= 64 && value[1] <= 127
	}
	return tailscaleIPv6Prefix.Contains(ip)
}
