package eventapi

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/google/uuid"
)

const (
	// MaxMessageLength is the most characters a message can have.
	MaxMessageLength = 500
	// keptMessages is how many messages are kept, older ones are dropped.
	keptMessages = 50
)

// ErrMessageInvalid is returned for an empty message, or one that is too long.
var ErrMessageInvalid = errors.New("a message needs 1 to 500 characters")

// Campaigns tells which campaign is being played.
type Campaigns interface {
	CurrentCampaign() string
}

// Messages keeps the latest messages of external clients, until the server stops.
type Messages struct {
	events    *appevents.MessageEvents
	campaigns Campaigns

	lock     sync.Mutex
	messages []appevents.ExternalMessage
}

// NewMessages creates a new Messages service.
func NewMessages(events *appevents.MessageEvents, campaigns Campaigns) *Messages {
	return &Messages{events: events, campaigns: campaigns}
}

// Send keeps the message of the token and tells about it.
func (m *Messages) Send(ctx context.Context, token *Token, text string) error {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxMessageLength {
		return ErrMessageInvalid
	}
	message := appevents.ExternalMessage{
		ID: uuid.NewString(), Sender: token.Name, Text: text, SentAt: time.Now(), CampaignID: m.campaigns.CurrentCampaign(),
	}

	m.lock.Lock()
	m.messages = append(m.messages, message)
	m.messages = m.messages[max(0, len(m.messages)-keptMessages):]
	m.lock.Unlock()

	Logger.From(ctx).Info("received a message", "tokenId", token.ID, "sender", token.Name, "campaignId", message.CampaignID, "text", text)
	m.events.AfterReceive.Call(ctx, message)

	return nil
}

// List returns the kept messages, oldest first.
func (m *Messages) List() []appevents.ExternalMessage {
	m.lock.Lock()
	defer m.lock.Unlock()

	return slices.Clone(m.messages)
}
