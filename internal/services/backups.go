package services

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"self-host-launchpad/internal/constants/json_models"
	"self-host-launchpad/internal/helpers"
)

type BackupService struct {
	store             helpers.JSONCRUD[json_models.AppModel]
	mu                sync.Mutex
	DestinationsSetup DestinationSetup
}

type DestinationSetup struct {
	service *BackupService
}

type BackupDestinationsDTO struct {
	Destinations []BackupDestinationDTO
}

type BackupDestinationDTO struct {
	ID                  string
	Type                json_models.BackupDestinationType
	DestinationFilepath string
	IP                  string
	User                string
	SSHKeyFilepath      string
}

func NewBackupService(store helpers.JSONCRUD[json_models.AppModel]) *BackupService {
	service := &BackupService{store: store}
	service.DestinationsSetup.service = service
	return service
}

func (s *DestinationSetup) Create(id string, destination json_models.BackupDestination) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("backup destination id is required")
	}
	var err error
	destination, err = normalizeBackupDestination(destination)
	if err != nil {
		return err
	}

	s.service.mu.Lock()
	defer s.service.mu.Unlock()

	config, err := s.loadConfig()
	if err != nil {
		return err
	}
	if _, exists := config.Backups.Destinations[id]; exists {
		return fmt.Errorf("backup destination %q already exists", id)
	}
	config.Backups.Destinations[id] = destination
	return s.saveConfig(config)
}

func (s *DestinationSetup) Update(id string, destination json_models.BackupDestination) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("backup destination id is required")
	}
	var err error
	destination, err = normalizeBackupDestination(destination)
	if err != nil {
		return err
	}

	s.service.mu.Lock()
	defer s.service.mu.Unlock()

	config, err := s.loadConfig()
	if err != nil {
		return err
	}
	if _, exists := config.Backups.Destinations[id]; !exists {
		return fmt.Errorf("backup destination %q not found", id)
	}
	config.Backups.Destinations[id] = destination
	return s.saveConfig(config)
}

func (s *DestinationSetup) Delete(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("backup destination id is required")
	}

	s.service.mu.Lock()
	defer s.service.mu.Unlock()

	config, err := s.loadConfig()
	if err != nil {
		return err
	}
	if _, exists := config.Backups.Destinations[id]; !exists {
		return fmt.Errorf("backup destination %q not found", id)
	}
	delete(config.Backups.Destinations, id)
	return s.saveConfig(config)
}

func (s *DestinationSetup) Read() (BackupDestinationsDTO, error) {
	s.service.mu.Lock()
	defer s.service.mu.Unlock()

	config, err := s.loadConfig()
	if err != nil {
		return BackupDestinationsDTO{}, err
	}

	destinations := make([]BackupDestinationDTO, 0, len(config.Backups.Destinations))
	for id, destination := range config.Backups.Destinations {
		destinations = append(destinations, BackupDestinationDTO{
			ID:                  id,
			Type:                destination.Type,
			DestinationFilepath: destination.DestinationFilepath,
			IP:                  destination.IP,
			User:                destination.User,
			SSHKeyFilepath:      destination.SSHKeyFilepath,
		})
	}
	sort.Slice(destinations, func(i, j int) bool {
		return destinations[i].ID < destinations[j].ID
	})
	return BackupDestinationsDTO{Destinations: destinations}, nil
}

func normalizeBackupDestination(destination json_models.BackupDestination) (json_models.BackupDestination, error) {
	destination.Type = json_models.BackupDestinationType(strings.TrimSpace(string(destination.Type)))
	switch destination.Type {
	case json_models.BackupDestinationInternal:
		destination.DestinationFilepath = strings.TrimSpace(destination.DestinationFilepath)
		if destination.DestinationFilepath == "" {
			return json_models.BackupDestination{}, fmt.Errorf("internal backup destination filepath is required")
		}
		destination.IP = ""
		destination.User = ""
		destination.SSHKeyFilepath = ""
		return destination, nil
	case json_models.BackupDestinationExternalServer:
		destination.IP = strings.TrimSpace(destination.IP)
		destination.User = strings.TrimSpace(destination.User)
		destination.SSHKeyFilepath = strings.TrimSpace(destination.SSHKeyFilepath)
		destination.DestinationFilepath = strings.TrimSpace(destination.DestinationFilepath)
		if destination.IP == "" || destination.User == "" || destination.SSHKeyFilepath == "" || destination.DestinationFilepath == "" {
			return json_models.BackupDestination{}, fmt.Errorf("external server backup destination requires IP, user, SSH key filepath, and destination filepath")
		}
		return destination, nil
	default:
		return json_models.BackupDestination{}, fmt.Errorf("unsupported backup destination type %q", destination.Type)
	}
}

func (s *DestinationSetup) loadConfig() (json_models.LaunchConfigModel, error) {
	raw, err := s.service.store.ReadJSONFile()
	if errors.Is(err, os.ErrNotExist) {
		return json_models.LaunchConfigModel{
			Apps: make(map[string]json_models.AppModel),
			Backups: json_models.BackupModel{
				Destinations: make(map[string]json_models.BackupDestination),
			},
		}, nil
	}
	if err != nil {
		return json_models.LaunchConfigModel{}, fmt.Errorf("read settings data: %w", err)
	}

	var config json_models.LaunchConfigModel
	if err := helpers.JsonModelEncode(raw, &config); err != nil {
		return json_models.LaunchConfigModel{}, fmt.Errorf("decode settings data: %w", err)
	}
	if config.Apps == nil {
		config.Apps = make(map[string]json_models.AppModel)
	}
	if config.Backups.Destinations == nil {
		config.Backups.Destinations = make(map[string]json_models.BackupDestination)
	}
	return config, nil
}

func (s *DestinationSetup) saveConfig(config json_models.LaunchConfigModel) error {
	raw, err := helpers.JsonModelDecode(config)
	if err != nil {
		return fmt.Errorf("encode settings data: %w", err)
	}
	if err := s.service.store.WriteJSONFile(raw); err != nil {
		return fmt.Errorf("write settings data: %w", err)
	}
	return nil
}
