package json_models

type LaunchConfigModel struct {
	Apps     map[string]AppModel `json:"apps"`
	Settings SettingsModel       `json:"settings"`
	Backups  BackupModel         `json:"backups"`
}

type BackupModel struct {
	Destinations map[string]BackupDestination `json:"destinations"`
}

type BackupDestinationType string

const (
	BackupDestinationInternal       BackupDestinationType = "internal"
	BackupDestinationExternalServer BackupDestinationType = "externalServer"
)

type BackupDestination struct {
	Type                BackupDestinationType `json:"type"`
	DestinationFilepath string                `json:"destination_filepath"`
	IP                  string                `json:"ip,omitempty"`
	User                string                `json:"user,omitempty"`
	SSHKeyFilepath      string                `json:"ssh_key_filepath,omitempty"`
}

type SettingsModel struct {
	MagicDNSBaseUrl string `json:"magic_dns_base_url"`
	Protocol        string `json:"protocol"`
}

type AppModel struct {
	Name                string `json:"name"`
	Port                string `json:"port"`
	Description         string `json:"description,omitempty"`
	DocURL              string `json:"doc_url,omitempty"`
	ClientMaxBodySizeMB *int   `json:"client_max_body_size_mb,omitempty"`
	SortOrder           int    `json:"sort_order,omitempty"`
}
