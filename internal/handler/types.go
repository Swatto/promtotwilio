package handler

// AlertManagerPayload is the part of the Alertmanager webhook payload we use.
// Other fields (groupLabels, commonLabels, externalURL...) are skipped while
// decoding instead of being allocated.
type AlertManagerPayload struct {
	Status string  `json:"status"`
	Alerts []Alert `json:"alerts"`
}

// Alert is the part of one Alertmanager alert we use. Labels stay a map
// because any of them can be referenced as $labels.<name>.
type Alert struct {
	Status      string            `json:"status"` // May be omitted by older/minimal senders
	Labels      map[string]string `json:"labels"`
	Annotations Annotations       `json:"annotations"`
	StartsAt    string            `json:"startsAt"`
}

// Annotations holds the only annotations the SMS text can come from. Keys are
// matched case-sensitively, like the map they replace.
type Annotations struct {
	Summary     string `json:"summary,case:strict"`
	Description string `json:"description,case:strict"`
}
