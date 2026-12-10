package json_models

type LaunchConfigModel struct {
	Apps     map[string]AppModel `json:"apps"`
	Settings SettingsModel       `json:"settings"`
}

type SettingsModel struct {
	MagicDNSBaseUrl string `json:"magic_dns_base_url"`
}

type AppModel struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	DocURL      string `json:"doc_url,omitempty"`
}
