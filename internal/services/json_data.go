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

func (s *AppsService) List() (json_models.AppsJSONModel, error) {
	return s.LoadJson()
}

// LoadJson loads the apps document and creates an empty document when missing.
func (s *AppsService) LoadJson() (json_models.AppsJSONModel, error) {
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
	if err := helpers.JsonModelEncode(patch, &app); err != nil {
		return json_models.AppModel{}, app_errors.BadRequest("invalid app JSON")
	}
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
	_, exists := apps.Apps[id]
	if !replace && exists {
		return json_models.AppModel{}, app_errors.Conflict(fmt.Sprintf("app %q already exists", id))
	}
	if replace && !exists {
		return json_models.AppModel{}, app_errors.NotFound(fmt.Sprintf("app %q not found", id))
	}
	s.store.AddJSONKeyValue(apps.Apps, id, app)
	return app, s.save(apps)
}

func (s *AppsService) loadJSON() (json_models.AppsJSONModel, error) {
	raw, err := s.store.ReadJSONFile()
	if errors.Is(err, os.ErrNotExist) {
		apps := json_models.AppsJSONModel{Apps: make(map[string]json_models.AppModel)}
		if err := s.save(apps); err != nil {
			return json_models.AppsJSONModel{}, err
		}
		return apps, nil
	}
	if err != nil {
		return json_models.AppsJSONModel{}, fmt.Errorf("read apps data: %w", err)
	}

	var apps json_models.AppsJSONModel
	if err := helpers.JsonModelEncode(raw, &apps); err != nil {
		return json_models.AppsJSONModel{}, fmt.Errorf("decode apps data: %w", err)
	}
	if apps.Apps == nil {
		apps.Apps = make(map[string]json_models.AppModel)
	}
	return apps, nil
}

func (s *AppsService) save(apps json_models.AppsJSONModel) error {
	raw, err := helpers.JsonModelDecode(apps)
	if err != nil {
		return fmt.Errorf("encode apps data: %w", err)
	}
	if err := s.store.WriteJSONFile(raw); err != nil {
		return fmt.Errorf("write apps data: %w", err)
	}
	return nil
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
	for name, value := range map[string]string{"url": app.URL, "doc_url": app.DocURL} {
		if value == "" && name == "doc_url" {
			continue
		}
		parsed, err := url.ParseRequestURI(value)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return app_errors.BadRequest(name + " must be an absolute http or https URL")
		}
	}
	return nil
}
