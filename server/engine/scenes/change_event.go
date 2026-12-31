package scenes

// ChangeEvent tells other software that the active scene or variant changed. It is the JSON published over MQTT and
// sent over the event API.
type ChangeEvent struct {
	Scene   string      `json:"scene"`
	Variant string      `json:"variant"`
	From    *ChangeFrom `json:"from,omitempty"` // Not set when no scene was active
}

// ChangeFrom is the scene and variant a [ChangeEvent] moved away from.
type ChangeFrom struct {
	Scene   string `json:"scene"`
	Variant string `json:"variant"`
}

// NewChangeEvent returns the event of a transition.
func NewChangeEvent(t *Transition) ChangeEvent {
	event := ChangeEvent{Scene: t.To.SceneID, Variant: t.To.VariantID}
	if !t.From.IsZero() {
		event.From = &ChangeFrom{Scene: t.From.SceneID, Variant: t.From.VariantID}
	}

	return event
}
