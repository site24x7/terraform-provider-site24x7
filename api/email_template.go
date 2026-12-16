package api

// EmailTemplate customises the content of the alert emails Site24x7 sends.
// A notification profile references one through its template_id.
type EmailTemplate struct {
	_           struct{} `type:"structure"` // Enforces key based initialization.
	TemplateID  string   `json:"template_id,omitempty"`
	DisplayName string   `json:"display_name"`
	Subject     string   `json:"subject"`
	// Message is sent even when empty, so removing it from the configuration
	// clears it in Site24x7 instead of leaving the old value in place.
	Message string `json:"message"`
}
