package events

// EditAction is what was done to the content of a campaign.
type EditAction string

// The actions of an [Edit].
const (
	Created       EditAction = "created"
	Updated       EditAction = "updated"
	Renamed       EditAction = "renamed"
	Deleted       EditAction = "deleted"
	Hidden        EditAction = "hidden"
	Unhidden      EditAction = "unhidden"
	TokenChanged  EditAction = "token_changed"
	MemberAdded   EditAction = "member_added"
	MemberRemoved EditAction = "member_removed"
)

// Edit tells what was done to which part of a campaign.
type Edit struct {
	CampaignID string
	// ID and Name are of what was edited, of the user for a membership.
	ID     string
	Name   string
	Action EditAction
}
