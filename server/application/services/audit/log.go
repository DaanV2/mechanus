// Package audit keeps the audit log of every campaign: who did what in it, and when.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var (
	logger = logging.Prefixed("audit")
	tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/audit")
)

// Writer stores the lines of the audit logs.
type Writer interface {
	// Append adds a line, without its newline, to the log of the campaign.
	Append(campaignID string, at time.Time, line []byte) error
}

// Actor is who did something: a user, a device or an API token.
type Actor struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// Entry is one line of an audit log.
type Entry struct {
	Time time.Time `json:"time"`
	// Actor is nil when nobody who is logged in did it, such as a player signing up with an invite.
	Actor  *Actor `json:"actor,omitempty"`
	Action string `json:"action"`
	// ID and Name are of what it was done to.
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Variant string `json:"variant,omitempty"`
	// Text is the message of an API token.
	Text string `json:"text,omitempty"`
}

// Log records what happens in the campaigns, it listens to the event bus. A change is never refused or undone because
// it can't be recorded, that is only logged.
type Log struct {
	writer Writer
}

// NewLog creates a Log that stores its entries with the writer.
func NewLog(writer Writer) *Log {
	return &Log{writer: writer}
}

// CampaignEdited records a change of a campaign or of its members.
func (l *Log) CampaignEdited(ctx context.Context, edit appevents.Edit) {
	entry := Entry{Actor: actorOf(ctx), Action: "campaign." + string(edit.Action), ID: edit.ID, Name: edit.Name}
	// Someone who signs up with an invite isn't logged in yet, they join by their own doing
	if entry.Actor == nil && edit.Action == appevents.MemberAdded {
		entry.Actor = &Actor{ID: edit.ID, Name: edit.Name}
	}
	l.record(ctx, edit.CampaignID, &entry)
}

// CharacterEdited records a change of a character.
func (l *Log) CharacterEdited(ctx context.Context, edit appevents.Edit) {
	l.edited(ctx, "character.", edit)
}

// EntryEdited records a change of a journal entry, never its text.
func (l *Log) EntryEdited(ctx context.Context, edit appevents.Edit) {
	l.edited(ctx, "journal_entry.", edit)
}

func (l *Log) edited(ctx context.Context, kind string, edit appevents.Edit) {
	l.record(ctx, edit.CampaignID, &Entry{Actor: actorOf(ctx), Action: kind + string(edit.Action), ID: edit.ID, Name: edit.Name})
}

// SceneChanged records that a scene was activated or switched variant. A scene resumed after a restart of the server
// was changed by nobody, and isn't recorded.
func (l *Log) SceneChanged(ctx context.Context, t *scenes.Transition) {
	actor := actorOf(ctx)
	if actor == nil {
		return
	}
	action := "scene.activated"
	// After a switch From is the scene of the other campaign
	if !t.Switched && t.From.SceneID == t.To.SceneID {
		action = "scene.variant_changed"
	}
	l.record(ctx, t.CampaignID, &Entry{Actor: actor, Action: action, ID: t.To.SceneID, Variant: t.To.VariantID})
}

// CampaignSwitched records that a campaign started or stopped being played.
func (l *Log) CampaignSwitched(ctx context.Context, e appevents.IDSwitch) {
	actor := actorOf(ctx)
	if e.OldID != "" {
		l.record(ctx, e.OldID, &Entry{Actor: actor, Action: "campaign.play_stopped"})
	}
	if e.NewID != "" {
		l.record(ctx, e.NewID, &Entry{Actor: actor, Action: "campaign.play_started"})
	}
}

// MessageReceived records a message of an API token in the campaign that is played, if one is.
func (l *Log) MessageReceived(ctx context.Context, m appevents.ExternalMessage) { //nolint:gocritic // Hooks are called with the value
	actor := actorOf(ctx)
	if actor == nil {
		actor = &Actor{Name: m.Sender}
	}
	l.record(ctx, m.CampaignID, &Entry{Actor: actor, Action: "message.received", ID: m.ID, Text: m.Text})
}

// record writes the entry to the log of the campaign, nothing without a campaign.
func (l *Log) record(ctx context.Context, campaignID string, entry *Entry) {
	if campaignID == "" {
		return
	}
	ctx, span := tracer.Start(ctx, "audit.Record", trace.WithAttributes(semconv.CampaignID.String(campaignID)))
	defer span.End()

	entry.Time = time.Now().UTC()
	line, err := json.Marshal(entry)
	if err == nil {
		err = l.writer.Append(campaignID, entry.Time, line)
	}
	if err != nil {
		err = fmt.Errorf("writing the audit log: %w", err)
		xtrace.Fail(span, err)
		logger.From(ctx).Error("could not record in the audit log", "campaignId", campaignID, "action", entry.Action, "error", err)
	}
}

type actorKey struct{}

// ContextWithActor says who makes the changes of the context, for whoever isn't logged in as a user or device, such as
// an API token.
func ContextWithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

// actorOf is who makes the changes of the context: see [ContextWithActor], else who is logged in. Nil when neither.
func actorOf(ctx context.Context) *Actor {
	if actor, ok := ctx.Value(actorKey{}).(Actor); ok {
		return &actor
	}
	jwt, err := authentication.JWTFromContext(ctx)
	if err != nil || !jwt.IsAuthenicated() {
		return nil
	}

	return &Actor{ID: jwt.Claims.User.ID, Name: jwt.Claims.User.Name}
}
