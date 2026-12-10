package json_models

type AppsJSONModel struct {
	Apps map[string]AppModel `json:"apps"`
}

type AppModel struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	DocURL      string `json:"doc_url,omitempty"`
}
