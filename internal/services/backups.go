package services

import (
	"fmt"
	"net/netip"
	"strings"

	"self-host-launchpad/internal/constants/json_models"
)

var tailscaleIPv6Prefix = netip.MustParsePrefix("fd7a:115c:a1e0::/48")

type BackupService struct {
	apps              *AppsService
	DestinationsSetup DestinationSetup
}

type DestinationSetup struct {
	service *BackupService
}

type BackupDestinationsDTO struct {
	Internal *InternalBackupDestinationDTO
	External *ExternalBackupDestinationDTO
}

type InternalBackupDestinationDTO struct {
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

func (s *DestinationSetup) CreateInternal(destination json_models.InternalBackupDestination) error {
	destination, err := normalizeInternalDestination(destination)
	if err != nil {
		return err
	}
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destinations.Internal != nil {
			return fmt.Errorf("internal backup destination already exists")
		}
		destinations.Internal = &destination
		return nil
	})
}

func (s *DestinationSetup) UpdateInternal(destination json_models.InternalBackupDestination) error {
	destination, err := normalizeInternalDestination(destination)
	if err != nil {
		return err
	}
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destinations.Internal == nil {
			return fmt.Errorf("internal backup destination not found")
		}
		destinations.Internal = &destination
		return nil
	})
}

func (s *DestinationSetup) DeleteInternal() error {
	return s.service.apps.UpdateBackupDestinations(func(destinations *json_models.BackupDestinations) error {
		if destinations.Internal == nil {
			return fmt.Errorf("internal backup destination not found")
		}
		destinations.Internal = nil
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
	if destination := config.Backups.Destinations.Internal; destination != nil {
		result.Internal = &InternalBackupDestinationDTO{DestinationPath: destination.DestinationPath}
	}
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

func normalizeInternalDestination(destination json_models.InternalBackupDestination) (json_models.InternalBackupDestination, error) {
	destination.DestinationPath = strings.TrimSpace(destination.DestinationPath)
	if destination.DestinationPath == "" {
		return json_models.InternalBackupDestination{}, fmt.Errorf("internal backup destination path is required")
	}
	return destination, nil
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
