package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	json_models "self-host-launchpad/internal/constants/json_models"
	app_errors "self-host-launchpad/internal/errors"
	"self-host-launchpad/internal/services"
)

const maxJSONBodyBytes = 1 << 20

type reorderAppsRequest struct {
	IDs []string `json:"ids"`
}

type Apps struct {
	service *services.AppsService
}

func NewApps(service *services.AppsService) *Apps {
	return &Apps{service: service}
}

func (a *Apps) List(w http.ResponseWriter, r *http.Request) {
	apps, err := a.service.List()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	app_errors.WriteJSON(w, http.StatusOK, apps)
}

func (a *Apps) Get(w http.ResponseWriter, r *http.Request) {
	app, err := a.service.Get(r.PathValue("id"))
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	app_errors.WriteJSON(w, http.StatusOK, app)
}

func (a *Apps) Create(w http.ResponseWriter, r *http.Request) {
	body, err := readJSONObject(r)
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	id, rawApp, err := createAppRequest(body)
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	app, err := a.service.Create(id, rawApp)
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	w.Header().Set("Location", "/api/apps/"+id)
	app_errors.WriteJSON(w, http.StatusCreated, app)
}

func (a *Apps) Replace(w http.ResponseWriter, r *http.Request) {
	rawApp, err := readJSONBody(r)
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	app, err := a.service.Replace(r.PathValue("id"), rawApp)
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	app_errors.WriteJSON(w, http.StatusOK, app)
}

func (a *Apps) Patch(w http.ResponseWriter, r *http.Request) {
	patch, err := readJSONBody(r)
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	app, err := a.service.Patch(r.PathValue("id"), patch)
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	app_errors.WriteJSON(w, http.StatusOK, app)
}

func (a *Apps) Delete(w http.ResponseWriter, r *http.Request) {
	if err := a.service.Delete(r.PathValue("id")); err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *Apps) Reorder(w http.ResponseWriter, r *http.Request) {
	body, err := readJSONBody(r)
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	var request reorderAppsRequest
	if err := json.Unmarshal(body, &request); err != nil || request.IDs == nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("invalid app order"))
		return
	}
	if err := a.service.Reorder(request.IDs); err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *Apps) SaveForm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("invalid app form"))
		return
	}
	clientMaxBodySizeMB, err := parseOptionalNonNegativeInt(r.PostForm.Get("client_max_body_size_mb"))
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("client_max_body_size_mb must be a non-negative integer"))
		return
	}
	app := json_models.AppModel{
		Name:                r.PostForm.Get("name"),
		Port:                r.PostForm.Get("port"),
		Description:         r.PostForm.Get("description"),
		DocURL:              r.PostForm.Get("doc_url"),
		ClientMaxBodySizeMB: clientMaxBodySizeMB,
	}
	if err := a.service.Save(r.PostForm.Get("id"), app); err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseOptionalNonNegativeInt(value string) (*int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return nil, errors.New("not a non-negative integer")
	}
	return &parsed, nil
}

func readJSONBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxJSONBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxJSONBodyBytes {
		return nil, errors.New("request body exceeds 1 MiB")
	}
	if !json.Valid(body) {
		return nil, errors.New("request body is not valid JSON")
	}
	return body, nil
}

func readJSONObject(r *http.Request) (map[string]json.RawMessage, error) {
	body, err := readJSONBody(r)
	if err != nil {
		return nil, err
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(body, &object); err != nil || object == nil {
		return nil, errors.New("request body must be a JSON object")
	}
	return object, nil
}

func createAppRequest(body map[string]json.RawMessage) (string, []byte, error) {
	idJSON, ok := body["id"]
	if !ok {
		return "", nil, errors.New("id is required")
	}
	var id string
	if err := json.Unmarshal(idJSON, &id); err != nil {
		return "", nil, errors.New("id must be a string")
	}
	delete(body, "id")
	rawApp, err := json.Marshal(body)
	return id, rawApp, err
}
