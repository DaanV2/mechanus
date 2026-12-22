package scenes

// Session is the continuous play of one campaign, it never starts or ends. The play state itself is kept per
// scene, see [State].
type Session struct {
	CampaignID string `json:"campaign_id"`
	SceneID    string `json:"scene_id,omitempty"` // The scene the campaign is playing, empty before its first activation
}
