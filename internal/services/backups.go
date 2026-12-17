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
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destination.DestinationPath == "" {
			delete(destinations.Internal, id)
			return nil
		}
		if _, exists := destinations.Internal[id]; !exists && len(destinations.Internal) >= MaxInternalBackupDestinations {
			return fmt.Errorf("maximum of %d internal backup destinations", MaxInternalBackupDestinations)
		}
		if destinations.Internal == nil {
			destinations.Internal = make(map[string]json_models.InternalBackupDestination)
		}
		destinations.Internal[id] = destination
		return nil
	})
}

func (s *DestinationSetup) DeleteInternal(id string) error {
	if !backupIDPattern.MatchString(id) {
		return fmt.Errorf("internal backup destination id is invalid")
	}
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		delete(destinations.Internal, id)
		return nil
	})
}

func (s *DestinationSetup) CreateExternal(destination json_models.ExternalBackupDestination) error {
	destination, err := normalizeExternalDestination(destination)
	if err != nil {
		return err
	}
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destinations.External != nil {
			return fmt.Errorf("external backup destination already exists")
		}
		destinations.External = &destination
		return nil
	})
}

func (s *DestinationSetup) UpdateExternal(destination json_models.ExternalBackupDestination) error {
	destination, err := normalizeExternalDestination(destination)
	if err != nil {
		return err
	}
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destinations.External == nil {
			return fmt.Errorf("external backup destination not found")
		}
		destinations.External = &destination
		return nil
	})
}

func (s *DestinationSetup) DeleteExternal() error {
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destinations.External == nil {
			return fmt.Errorf("external backup destination not found")
		}
		destinations.External = nil
		return nil
	})
}

func (s *DestinationSetup) Read() (BackupDestinationsDTO, error) {
	config, err := s.service.apps.LoadJson()
	if err != nil {
		return BackupDestinationsDTO{}, err
	}
	result := BackupDestinationsDTO{}
	for id, destination := range config.Backups.Destinations.Internal {
		result.Internal = append(result.Internal, InternalBackupDestinationDTO{ID: id, DestinationPath: destination.DestinationPath})
	}
	sort.Slice(result.Internal, func(i, j int) bool { return result.Internal[i].ID < result.Internal[j].ID })
	if destination := config.Backups.Destinations.External; destination != nil {
		result.External = &ExternalBackupDestinationDTO{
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
