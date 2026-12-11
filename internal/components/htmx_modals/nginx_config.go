package htmx_modals

import (
	"fmt"
	"strconv"
	"strings"

	"self-host-launchpad/internal/constants/json_models"
)

type NginxConfigData struct {
	Text  string
	Error string
}

func NewNginxConfigData(app json_models.AppModel, settings json_models.SettingsModel) NginxConfigData {
	port, err := strconv.Atoi(strings.TrimSpace(app.Port))
	if err != nil || port < 2 || port > 65535 {
		return NginxConfigData{Error: "app port must be a number from 2 to 65535"}
	}
	magicDNSBaseURL := strings.TrimSpace(settings.MagicDNSBaseUrl)
	if magicDNSBaseURL == "" {
		return NginxConfigData{Error: "Magic DNS base URL is required"}
	}

	clientMaxBodySize := ""
	if app.ClientMaxBodySizeMB != nil {
		if *app.ClientMaxBodySizeMB == 0 {
			clientMaxBodySize = "    client_max_body_size 0;\n\n"
		} else {
			clientMaxBodySize = fmt.Sprintf("    client_max_body_size %dm;\n\n", *app.ClientMaxBodySizeMB)
		}
	}

	return NginxConfigData{Text: fmt.Sprintf(`# %s
server {
    listen %d ssl;
    server_name %s;

%s    ssl_certificate /etc/nginx/certs/tailscale/%s.crt;
    ssl_certificate /etc/nginx/certs/tailscale/%s.key;

    location / {
        proxy_pass http://127.0.0.1:%d;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}`, app.Name, port-1, magicDNSBaseURL, clientMaxBodySize, magicDNSBaseURL, magicDNSBaseURL, port)}
}
