package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	json_models "self-host-launchpad/internal/constants/json_models"
	"self-host-launchpad/internal/helpers"
	"self-host-launchpad/internal/services"
)

func TestSettingsNginxConfig(t *testing.T) {
	service := services.NewAppsService(helpers.NewJSONFile[json_models.AppModel](filepath.Join(t.TempDir(), "settings.json")))
	_, err := service.Create("my-app", []byte(`{"name":"<script>","port":"8080","description":"Example","doc_url":"https://example.com/docs"}`))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/htmx/settings/apps/my-app/nginx-config", nil)
	request.SetPathValue("id", "my-app")
	response := httptest.NewRecorder()

	NewSettings(service).NginxConfig(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	for _, want := range []string{
		`id="nginx-config-my-app"`,
		`data-copy-target="#nginx-config-my-app"`,
		`&lt;script&gt;`,
		`# Port: 8080`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("response missing %q: %s", want, body)
		}
	}
}
