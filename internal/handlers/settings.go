package handlers

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"self-host-launchpad/internal/components/htmx_modals"
	json_models "self-host-launchpad/internal/constants/json_models"
	app_errors "self-host-launchpad/internal/errors"
	"self-host-launchpad/internal/pages"
	"self-host-launchpad/internal/pages/htmx"
	"self-host-launchpad/internal/services"

	"github.com/a-h/templ"
)

type Settings struct {
	apps    *services.AppsService
	backups *services.BackupService
	sshKeys *services.SSHKeyService
}

func NewSettings(apps *services.AppsService, backups *services.BackupService, sshKeys *services.SSHKeyService) *Settings {
	return &Settings{apps: apps, backups: backups, sshKeys: sshKeys}
}

func (h *Settings) Page(w http.ResponseWriter, r *http.Request) {
	apps, draftID, status, err := h.data(r.Context())
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(pages.SettingsPage(apps, draftID, status)).ServeHTTP(w, r)
}

func (h *Settings) Fragment(w http.ResponseWriter, r *http.Request) {
	apps, draftID, status, err := h.data(r.Context())
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(htmx.Settings(apps, draftID, status)).ServeHTTP(w, r)
}

func (h *Settings) HomePage(w http.ResponseWriter, r *http.Request) {
	apps, err := h.apps.LoadJson()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(pages.Index(apps)).ServeHTTP(w, r)
}

func (h *Settings) HomeFragment(w http.ResponseWriter, r *http.Request) {
	apps, err := h.apps.LoadJson()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(pages.Home(apps)).ServeHTTP(w, r)
}

func (h *Settings) DocsPage(w http.ResponseWriter, r *http.Request) {
	magicDNSBaseURL, err := h.docsMagicDNSBaseURL()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(pages.DocsPage(magicDNSBaseURL)).ServeHTTP(w, r)
}

func (h *Settings) DocsFragment(w http.ResponseWriter, r *http.Request) {
	magicDNSBaseURL, err := h.docsMagicDNSBaseURL()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(htmx.Docs(magicDNSBaseURL)).ServeHTTP(w, r)
}

func (h *Settings) BackupsPage(w http.ResponseWriter, r *http.Request) {
	h.renderBackups(w, r)
}

func (h *Settings) BackupsFragment(w http.ResponseWriter, r *http.Request) {
	h.renderBackupsFragment(w, r)
}

func (h *Settings) SaveBackupDestination(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("invalid backup destination form"))
		return
	}
	destinations, err := h.backups.DestinationsSetup.Read()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	switch r.PostForm.Get("destination_type") {
	case "external":
		var port uint64
		port, err = strconv.ParseUint(r.PostForm.Get("port"), 10, 16)
		if err == nil {
			destination := json_models.ExternalBackupDestination{DestinationPath: r.PostForm.Get("destination_path"), TailscaleIP: r.PostForm.Get("tailscale_ip"), User: r.PostForm.Get("user"), SSHKeyPath: "data/ssh/backup", Port: uint16(port)}
			if destinations.External == nil {
				err = h.backups.DestinationsSetup.CreateExternal(destination)
			} else {
				err = h.backups.DestinationsSetup.UpdateExternal(destination)
			}
		}
	default:
		err = app_errors.BadRequest("invalid backup destination type")
	}
	if err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	h.renderBackupsFragment(w, r)
}

func (h *Settings) NewInternalBackupDestination(w http.ResponseWriter, r *http.Request) {
	destinations, err := h.backups.DestinationsSetup.Read()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	if len(destinations.Internal) >= services.MaxInternalBackupDestinations {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(fmt.Sprintf("maximum of %d internal backup destinations", services.MaxInternalBackupDestinations)))
		return
	}
	templ.Handler(htmx.InternalBackupDestinationForm(newBackupID(), services.InternalBackupDestinationDTO{})).ServeHTTP(w, r)
}

func (h *Settings) SaveInternalBackupDestination(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("invalid internal backup destination form"))
		return
	}
	id := r.PostForm.Get("id")
	destination := json_models.InternalBackupDestination{DestinationPath: r.PostForm.Get("destination_path")}
	if err := h.backups.DestinationsSetup.SaveInternal(id, destination); err != nil {
		if errors.Is(err, services.ErrInvalidInternalBackupDestinationPath) {
			destinations, readErr := h.backups.DestinationsSetup.Read()
			if readErr != nil {
				app_errors.WriteHTTPError(w, readErr)
				return
			}
			reset := services.InternalBackupDestinationDTO{ID: id}
			for _, saved := range destinations.Internal {
				if saved.ID == id {
					reset = saved
					break
				}
			}
			w.Header().Set("HX-Reswap", "outerHTML")
			w.Header().Set("HX-Trigger", `{"toast":{"message":"Invalid internal backup destination path","kind":"error"}}`)
			templ.Handler(htmx.InternalBackupDestinationForm(id, reset)).ServeHTTP(w, r)
			return
		}
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	if strings.TrimSpace(destination.DestinationPath) != "" {
		w.Header().Set("HX-Trigger", `{"toast":{"message":"Backup destination saved","kind":"success"}}`)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Settings) DeleteInternalBackupDestination(w http.ResponseWriter, r *http.Request) {
	if err := h.backups.DestinationsSetup.DeleteInternal(r.PathValue("id")); err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(err.Error()))
		return
	}
	destinations, err := h.backups.DestinationsSetup.Read()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", `{"toast":{"message":"Backup destination removed from configuration","kind":"success"}}`)
	templ.Handler(htmx.InternalBackupDestinationHeader(len(destinations.Internal), true)).ServeHTTP(w, r)
}

func (h *Settings) CreateBackupSSHKey(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	result := h.sshKeys.Create(ctx, services.SSHKeyRequest{ID: "backup"})
	if !result.Success {
		app_errors.WriteHTTPError(w, app_errors.BadRequest(result.Error))
		return
	}
	w.Header().Set("HX-Trigger", `{"toast":{"message":"SSH key created","kind":"success"}}`)
	templ.Handler(htmx.BackupSSHKeyStatus(result, true)).ServeHTTP(w, r)
}

func (h *Settings) renderBackups(w http.ResponseWriter, r *http.Request) {
	destinations, key, err := h.backupData()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(pages.BackupsPage(destinations, key)).ServeHTTP(w, r)
}

func (h *Settings) renderBackupsFragment(w http.ResponseWriter, r *http.Request) {
	destinations, key, err := h.backupData()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(htmx.Backups(destinations, key)).ServeHTTP(w, r)
}

func (h *Settings) backupData() (services.BackupDestinationsDTO, services.SSHKeyResult, error) {
	destinations, err := h.backups.DestinationsSetup.Read()
	if err != nil {
		return services.BackupDestinationsDTO{}, services.SSHKeyResult{}, err
	}
	if len(destinations.Internal) == 0 {
		destinations.Internal = []services.InternalBackupDestinationDTO{{ID: newBackupID()}}
	}
	return destinations, h.sshKeys.Read("backup"), nil
}

func (h *Settings) NewForm(w http.ResponseWriter, r *http.Request) {
	templ.Handler(htmx.AppForm(newAppID(), json_models.AppModel{})).ServeHTTP(w, r)
}

func (h *Settings) SaveMagicDNS(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("invalid settings form"))
		return
	}
	protocol := r.PostForm.Get("protocol")
	if protocol == "" {
		protocol = "tailscale"
	}
	if protocol != "tailscale" && protocol != "tailcat" {
		app_errors.WriteHTTPError(w, app_errors.BadRequest("invalid protocol"))
		return
	}
	if err := h.apps.SaveSettings(json_models.SettingsModel{
		MagicDNSBaseUrl: r.PostForm.Get("magic_dns_base_url"),
		Protocol:        protocol,
	}); err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Settings) ActionModal(w http.ResponseWriter, r *http.Request) {
	var title string
	switch r.PathValue("action") {
	case "add-device":
		title = "Add Device"
	case "status":
		title = "Status"
	case "initialize":
		title = "Initialize"
	default:
		app_errors.WriteHTTPError(w, app_errors.NotFound("settings action not found"))
		return
	}
	templ.Handler(htmx_modals.Action(title)).ServeHTTP(w, r)
}

func (h *Settings) NginxConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	app, err := h.apps.Get(id)
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	config, err := h.apps.LoadJson()
	if err != nil {
		app_errors.WriteHTTPError(w, err)
		return
	}
	templ.Handler(htmx_modals.NginxConfig(id, app, config.Settings)).ServeHTTP(w, r)
}

func (h *Settings) docsMagicDNSBaseURL() (string, error) {
	apps, err := h.apps.LoadJson()
	if err != nil {
		return "", err
	}
	magicDNSBaseURL := strings.TrimSpace(apps.Settings.MagicDNSBaseUrl)
	if magicDNSBaseURL == "" {
		return "<your_magic_dns_name.ts.net>", nil
	}
	return magicDNSBaseURL, nil
}

func (h *Settings) data(ctx context.Context) (json_models.LaunchConfigModel, string, services.TailscaleStatus, error) {
	apps, err := h.apps.LoadJson()
	if err != nil {
		return json_models.LaunchConfigModel{}, "", services.TailscaleStatus{}, err
	}
	statusCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	status := services.GetStatus(statusCtx)
	if len(apps.Apps) != 0 {
		return apps, "", status, nil
	}
	return apps, newAppID(), status, nil
}

func newAppID() string { return newID("app") }

func newBackupID() string { return newID("backup") }

func newID(prefix string) string {
	var value [8]byte
	if _, err := rand.Read(value[:]); err != nil {
		return prefix
	}
	return fmt.Sprintf("%s_%x", prefix, value)
}
