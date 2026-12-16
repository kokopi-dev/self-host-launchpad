package json_models

type LaunchConfigModel struct {
	Apps     map[string]AppModel `json:"apps"`
	Settings SettingsModel       `json:"settings"`
	Backups  BackupModel         `json:"backups"`
}

type BackupModel struct {
	Destinations BackupDestinations `json:"destinations"`
}

type BackupDestinations struct {
	Internal map[string]InternalBackupDestination `json:"internal,omitempty"`
	External *ExternalBackupDestination           `json:"external,omitempty"`
}

type InternalBackupDestination struct {
	DestinationPath string `json:"destination_path"`
}

type ExternalBackupDestination struct {
	DestinationPath string `json:"destination_path"`
	TailscaleIP     string `json:"tailscale_ip"`
	User            string `json:"user"`
	SSHKeyPath      string `json:"ssh_key_path"`
	Port            uint16 `json:"port"`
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
