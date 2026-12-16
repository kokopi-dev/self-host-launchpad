package services

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"

	"self-host-launchpad/internal/constants/json_models"
	app_errors "self-host-launchpad/internal/errors"
	"self-host-launchpad/internal/helpers"
)

var appIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

type AppsService struct {
	store helpers.JSONCRUD[json_models.AppModel]
	mu    sync.Mutex
}

func NewAppsService(store helpers.JSONCRUD[json_models.AppModel]) *AppsService {
	return &AppsService{store: store}
}

func (s *AppsService) List() (json_models.LaunchConfigModel, error) {
	return s.LoadJson()
}

// LoadJson loads the apps document and creates an empty document when missing.
func (s *AppsService) LoadJson() (json_models.LaunchConfigModel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadJSON()
}

func (s *AppsService) Get(id string) (json_models.AppModel, error) {
	if err := validID(id); err != nil {
		return json_models.AppModel{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	apps, err := s.loadJSON()
	if err != nil {
		return json_models.AppModel{}, err
	}
	app, ok := apps.Apps[id]
	if !ok {
		return json_models.AppModel{}, app_errors.NotFound(fmt.Sprintf("app %q not found", id))
	}
	return app, nil
}

func (s *AppsService) Create(id string, rawApp []byte) (json_models.AppModel, error) {
	return s.write(id, rawApp, false)
}

func (s *AppsService) Replace(id string, rawApp []byte) (json_models.AppModel, error) {
	return s.write(id, rawApp, true)
}

// Save creates, updates, or removes a settings form app.
func (s *AppsService) Save(id string, app json_models.AppModel) error {
	if err := validID(id); err != nil {
		return err
	}
	if err := validateDraft(app); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	apps, err := s.loadJSON()
	if err != nil {
		return err
	}
	if emptyApp(app) {
		if _, ok := apps.Apps[id]; !ok {
			return nil
		}
		s.store.RemoveJSONKeyValue(apps.Apps, id)
		return s.save(apps)
	}
	if existing, ok := apps.Apps[id]; ok {
		app.SortOrder = existing.SortOrder
	} else {
		app.SortOrder = nextSortOrder(apps.Apps)
	}
	s.store.AddJSONKeyValue(apps.Apps, id, app)
	return s.save(apps)
}

func (s *AppsService) Reorder(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	apps, err := s.loadJSON()
	if err != nil {
		return err
	}
	if len(ids) != len(apps.Apps) {
		return app_errors.BadRequest("app order must include every app exactly once")
	}
	seen := make(map[string]struct{}, len(ids))
	for index, id := range ids {
		if _, ok := apps.Apps[id]; !ok {
			return app_errors.BadRequest("app order contains an unknown app")
		}
		if _, ok := seen[id]; ok {
			return app_errors.BadRequest("app order contains duplicate apps")
		}
		seen[id] = struct{}{}
		app := apps.Apps[id]
		app.SortOrder = index + 1
		apps.Apps[id] = app
	}
	return s.save(apps)
}

func (s *AppsService) SaveSettings(settings json_models.SettingsModel) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.loadJSON()
	if err != nil {
		return err
	}
	config.Settings = settings
	return s.save(config)
}

func (s *AppsService) UpdateBackupDestinations(update func(*json_models.BackupDestinations) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.loadJSON()
	if err != nil {
		return err
	}
	if err := update(&config.Backups.Destinations); err != nil {
		return err
	}
	return s.save(config)
}

func (s *AppsService) Patch(id string, patch []byte) (json_models.AppModel, error) {
	if err := validID(id); err != nil {
		return json_models.AppModel{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	apps, err := s.loadJSON()
	if err != nil {
		return json_models.AppModel{}, err
	}
	app, ok := apps.Apps[id]
	if !ok {
		return json_models.AppModel{}, app_errors.NotFound(fmt.Sprintf("app %q not found", id))
	}
	sortOrder := app.SortOrder
	if err := helpers.JsonModelEncode(patch, &app); err != nil {
		return json_models.AppModel{}, app_errors.BadRequest("invalid app JSON")
	}
	app.SortOrder = sortOrder
	if err := validateApp(app); err != nil {
		return json_models.AppModel{}, err
	}
	s.store.AddJSONKeyValue(apps.Apps, id, app)
	return app, s.save(apps)
}

func (s *AppsService) Delete(id string) error {
	if err := validID(id); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	apps, err := s.loadJSON()
	if err != nil {
		return err
	}
	if _, ok := apps.Apps[id]; !ok {
		return app_errors.NotFound(fmt.Sprintf("app %q not found", id))
	}
	s.store.RemoveJSONKeyValue(apps.Apps, id)
	return s.save(apps)
}

func (s *AppsService) write(id string, rawApp []byte, replace bool) (json_models.AppModel, error) {
	if err := validID(id); err != nil {
		return json_models.AppModel{}, err
	}
	var app json_models.AppModel
	if err := helpers.JsonModelEncode(rawApp, &app); err != nil {
		return json_models.AppModel{}, app_errors.BadRequest("invalid app JSON")
	}
	if err := validateApp(app); err != nil {
		return json_models.AppModel{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	apps, err := s.loadJSON()
	if err != nil {
		return json_models.AppModel{}, err
	}
	existing, exists := apps.Apps[id]
	if !replace && exists {
		return json_models.AppModel{}, app_errors.Conflict(fmt.Sprintf("app %q already exists", id))
	}
	if replace && !exists {
		return json_models.AppModel{}, app_errors.NotFound(fmt.Sprintf("app %q not found", id))
	}
	if exists {
		app.SortOrder = existing.SortOrder
	} else {
		app.SortOrder = nextSortOrder(apps.Apps)
	}
	s.store.AddJSONKeyValue(apps.Apps, id, app)
	return app, s.save(apps)
}

func (s *AppsService) loadJSON() (json_models.LaunchConfigModel, error) {
	raw, err := s.store.ReadJSONFile()
	if errors.Is(err, os.ErrNotExist) {
		config := json_models.LaunchConfigModel{
			Apps: make(map[string]json_models.AppModel),
		}
		if err := s.save(config); err != nil {
			return json_models.LaunchConfigModel{}, err
		}
		return config, nil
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
	return config, nil
}

func (s *AppsService) save(config json_models.LaunchConfigModel) error {
	raw, err := helpers.JsonModelDecode(config)
	if err != nil {
		return fmt.Errorf("encode settings data: %w", err)
	}
	if err := s.store.WriteJSONFile(raw); err != nil {
		return fmt.Errorf("write settings data: %w", err)
	}
	return nil
}

func nextSortOrder(apps map[string]json_models.AppModel) int {
	next := 1
	for _, app := range apps {
		if app.SortOrder >= next {
			next = app.SortOrder + 1
		}
	}
	return next
}

func validID(id string) error {
	if !appIDPattern.MatchString(id) {
		return app_errors.BadRequest("app id must contain only letters, numbers, underscores, or hyphens")
	}
	return nil
}

func validateApp(app json_models.AppModel) error {
	if strings.TrimSpace(app.Name) == "" {
		return app_errors.BadRequest("name is required")
	}
	if strings.TrimSpace(app.Port) == "" {
		return app_errors.BadRequest("port is required")
	}
	return validateDraft(app)
}

func validateDraft(app json_models.AppModel) error {
	if app.ClientMaxBodySizeMB != nil && *app.ClientMaxBodySizeMB < 0 {
		return app_errors.BadRequest("client_max_body_size_mb must be a non-negative integer")
	}
	if app.DocURL == "" {
		return nil
	}
	parsed, err := url.ParseRequestURI(app.DocURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return app_errors.BadRequest("doc_url must be an absolute http or https URL")
	}
	return nil
}

func emptyApp(app json_models.AppModel) bool {
	return strings.TrimSpace(app.Name) == "" && strings.TrimSpace(app.Port) == "" && strings.TrimSpace(app.Description) == "" && strings.TrimSpace(app.DocURL) == "" && app.ClientMaxBodySizeMB == nil
}
