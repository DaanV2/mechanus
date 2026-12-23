package grpc

import (
	"context"
	"errors"
	"slices"
	"time"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	updatesv1 "github.com/DaanV2/mechanus/server/proto/updates/v1"
	"github.com/DaanV2/mechanus/server/proto/updates/v1/updatesv1connect"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var _ updatesv1connect.UpdateServiceHandler = &UpdateServiceHandler{}

const (
	UpdateLogger logging.Prefixed = "grpc-updates"

	// DefaultKeepAlive is how long an update stream stays silent at most. The pages reconnect when they hear nothing for
	// longer.
	DefaultKeepAlive = 30 * time.Second

	// maxTopics is more than any page follows.
	maxTopics = 16
)

var (
	// ErrNoTopics is returned when a page follows nothing, or too much.
	ErrNoTopics = errors.New("expecting 1 to 16 topics")
	// ErrUnknownTopic is returned for a topic without a kind, or one this server doesn't know.
	ErrUnknownTopic = errors.New("unknown topic")
)

// UpdateServiceHandler implements the updates gRPC service: it tells pages which topics changed. It never sends what
// they changed into, the pages read that with the calls that check who may see it.
type UpdateServiceHandler struct {
	updates  *updates.Service
	sessions *authentication.SessionWatcher
	// campaigns decides who can see a campaign
	campaigns *CampaignServiceHandler
	keepAlive time.Duration
}

// NewUpdateServiceHandler creates a new UpdateServiceHandler, whose streams are never silent for longer than keepAlive.
func NewUpdateServiceHandler(updateService *updates.Service, sessions *authentication.SessionWatcher, campaigns *CampaignServiceHandler, keepAlive time.Duration) *UpdateServiceHandler {
	return &UpdateServiceHandler{updates: updateService, sessions: sessions, campaigns: campaigns, keepAlive: keepAlive}
}

// Subscribe implements updatesv1connect.UpdateServiceHandler. A topic is open to who may do the call it is read with,
// one that isn't refuses them all.
func (h *UpdateServiceHandler) Subscribe(ctx context.Context, req *connect.Request[updatesv1.SubscribeRequest], stream *connect.ServerStream[updatesv1.SubscribeResponse]) error {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return err
	}
	topics, err := fromTopics(req.Msg.GetTopics())
	if err != nil {
		return err
	}

	// Subscribed before the checks: who may read a topic can change in between, and that ends the subscription
	subscription, err := h.updates.Subscribe(topics...)
	if err != nil {
		return connect.NewError(connect.CodeUnavailable, err)
	}
	defer subscription.Close()
	for _, topic := range topics {
		if err := h.checkTopic(ctx, jwt, topic); err != nil {
			return err
		}
	}

	// The stream doesn't outlive the token it was opened with
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var expiresAt time.Time
	if jwt.Claims.ExpiresAt != nil {
		expiresAt = jwt.Claims.ExpiresAt.Time
	}
	token := authentication.BearerFromHeaders(req.Header())
	go func() {
		defer cancel()
		_ = h.sessions.Watch(ctx, token, expiresAt) // It logs why
	}()

	return h.subscribe(ctx, topics, subscription, stream)
}

// checkTopic returns a connect error when the caller may not read the topic.
func (h *UpdateServiceHandler) checkTopic(ctx context.Context, jwt authentication.JWTContext, topic updates.Topic) error {
	switch topic.Kind {
	case updates.KindScene: // As SceneService.GetActive
		_, err := requireRole(ctx, roles.GM)

		return err
	case updates.KindJournal: // As JournalService.List
		_, err := h.campaigns.visibleCampaign(ctx, jwt, topic.CampaignID)

		return err
	}

	return connect.NewError(connect.CodeInvalidArgument, ErrUnknownTopic)
}

// subscribe sends which topics changed until ctx or the subscription ends, the caller has done the checks. An end is no
// error, whatever the reason: the page subscribes again, and is refused then if it has to be.
func (h *UpdateServiceHandler) subscribe(ctx context.Context, topics []updates.Topic, subscription *updates.Subscription, stream *connect.ServerStream[updatesv1.SubscribeResponse]) error {
	defer countUpdateStream(ctx)()
	logger := UpdateLogger.From(ctx, "topics", topicNames(topics))
	logger.Debug("update stream opened")
	defer logger.Debug("update stream ended")

	// Confirms the subscription
	if err := stream.Send(&updatesv1.SubscribeResponse{}); err != nil {
		return clientLeft(err)
	}
	for {
		changed, err := h.next(ctx, subscription)
		if err != nil {
			return nil //nolint:nilerr // The stream is over, see above
		}
		if len(changed) == 0 {
			err = stream.Send(&updatesv1.SubscribeResponse{})
		} else {
			err = signal(ctx, stream, changed)
		}
		if err != nil {
			return clientLeft(err)
		}
	}
}

// next returns the topics that changed, or none when nothing did for so long that the stream needs a sign of life.
func (h *UpdateServiceHandler) next(ctx context.Context, subscription *updates.Subscription) ([]updates.Topic, error) {
	quiet, cancel := context.WithTimeout(ctx, h.keepAlive)
	defer cancel()

	changed, err := subscription.Next(quiet)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		return nil, nil
	}

	return changed, err
}

// signal tells the page which topics changed. A trace of its own, linked to the stream: the stream's trace would
// otherwise grow for as long as it lasts.
func signal(ctx context.Context, stream *connect.ServerStream[updatesv1.SubscribeResponse], changed []updates.Topic) error {
	_, span := tracer.Start(ctx, "updates.Signal", trace.WithNewRoot(), trace.WithLinks(trace.LinkFromContext(ctx)),
		trace.WithAttributes(attribute.StringSlice("update.topics", topicNames(changed))))
	defer span.End()

	if err := stream.Send(&updatesv1.SubscribeResponse{Changed: toTopics(changed)}); err != nil {
		xtrace.Fail(span, err)

		return err
	}

	return nil
}

// clientLeft is the error of a message that could not be sent: the page is gone.
func clientLeft(err error) error {
	return connect.NewError(connect.CodeCanceled, err)
}

// fromTopics returns the topics that are asked for, each once.
func fromTopics(topics []*updatesv1.Topic) ([]updates.Topic, error) {
	if len(topics) == 0 || len(topics) > maxTopics {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrNoTopics)
	}

	result := make([]updates.Topic, 0, len(topics))
	for _, t := range topics {
		var topic updates.Topic
		switch v := t.GetTopic().(type) {
		case *updatesv1.Topic_Scene:
			topic = updates.Scene()
		case *updatesv1.Topic_Journal:
			topic = updates.Journal(v.Journal.GetCampaignId())
		default:
			return nil, connect.NewError(connect.CodeInvalidArgument, ErrUnknownTopic)
		}
		if !slices.Contains(result, topic) {
			result = append(result, topic)
		}
	}

	return result, nil
}

func toTopics(topics []updates.Topic) []*updatesv1.Topic {
	result := make([]*updatesv1.Topic, 0, len(topics))
	for _, topic := range topics {
		switch topic.Kind {
		case updates.KindScene:
			result = append(result, &updatesv1.Topic{Topic: &updatesv1.Topic_Scene{Scene: &updatesv1.SceneTopic{}}})
		case updates.KindJournal:
			result = append(result, &updatesv1.Topic{Topic: &updatesv1.Topic_Journal{Journal: &updatesv1.JournalTopic{CampaignId: topic.CampaignID}}})
		}
	}

	return result
}

func topicNames(topics []updates.Topic) []string {
	names := make([]string, 0, len(topics))
	for _, topic := range topics {
		names = append(names, topic.String())
	}

	return names
}
