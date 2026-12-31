package updates

// Kind is what a topic is about.
type Kind string

const (
	// KindScene is the scene being played, without what only moves on its battle maps.
	KindScene Kind = "scene"
	// KindJournal is the journal of a campaign, with its notes.
	KindJournal Kind = "journal"
	// KindMessages are the messages of external clients.
	KindMessages Kind = "messages"
)

// Topic is something a page can follow.
type Topic struct {
	Kind       Kind
	CampaignID string // Only of a journal
}

// Scene is the topic of the scene being played.
func Scene() Topic {
	return Topic{Kind: KindScene}
}

// Journal is the topic of the journal of a campaign.
func Journal(campaignID string) Topic {
	return Topic{Kind: KindJournal, CampaignID: campaignID}
}

// Messages is the topic of the messages of external clients.
func Messages() Topic {
	return Topic{Kind: KindMessages}
}

// String returns the kind, followed by the campaign when it has one.
func (t Topic) String() string {
	if t.CampaignID == "" {
		return string(t.Kind)
	}

	return string(t.Kind) + ":" + t.CampaignID
}
