package websocket

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"
	cwebsocket "github.com/coder/websocket"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"

	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	pagesv1 "github.com/DaanV2/mechanus/server/proto/pages/v1"
)

// pageWriteTimeout limits how long a page that stopped reading keeps its connection.
const pageWriteTimeout = 10 * time.Second

// page is the connection of one open page.
type page struct {
	*PagesHandler
	conn     *cwebsocket.Conn
	identity *authentication.Identity
}

// read handles what the page asks for, until the connection ends.
func (p *page) read(ctx context.Context) {
	var stop func() // Of the topics it follows now
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	defer func() { _ = p.conn.CloseNow() }() // Before stop, which waits for a message that is being written

	logger := PagesLogger.From(ctx)
	for {
		kind, data, err := p.conn.Read(ctx)
		if err != nil {
			logger.Debug("could not read from the page, it is gone", "error", err)

			return
		}
		if kind != cwebsocket.MessageBinary {
			logger.Warn("unsupported websocket message type", "type", kind)
			p.close(ctx, cwebsocket.StatusUnsupportedData, "only binary messages are supported")

			return
		}
		var msg pagesv1.ClientMessage
		if err := proto.Unmarshal(data, &msg); err != nil {
			logger.Warn("could not parse websocket message", "error", err)
			p.close(ctx, cwebsocket.StatusInvalidFramePayloadData, "could not parse the message")

			return
		}

		follow := msg.GetFollow()
		if follow == nil {
			logger.Warn("ignored an unknown message")

			continue
		}
		if stop != nil {
			stop()
		}
		stop = p.start(ctx, follow.GetTopics())
	}
}

// start follows the topics in the background, until the returned function is called. That one waits, so nothing about
// these topics is sent after it.
func (p *page) start(ctx context.Context, topics []*pagesv1.Topic) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.follow(ctx, topics)
	}()

	return func() {
		cancel()
		<-done
	}
}

// follow tells the page about the topics until ctx ends or it is refused. The subscription also ends when who may read
// a topic changed: then the page is checked again.
func (p *page) follow(ctx context.Context, requested []*pagesv1.Topic) {
	for {
		subscription, err := p.subscribe(ctx, requested)
		if err != nil {
			p.notFollowing(ctx, err)

			return
		}
		err = p.tell(ctx, subscription)
		subscription.Close()
		if !errors.Is(err, updates.ErrEnded) {
			return // The page is gone, or follows something else
		}
	}
}

// subscribe checks whether the page may follow the topics, and subscribes to them. The error is a [*refusal] when it
// may not. A trace of its own, linked to the connection: that one would otherwise grow for as long as it lasts.
func (p *page) subscribe(ctx context.Context, requested []*pagesv1.Topic) (*updates.Subscription, error) {
	ctx, span := tracer.Start(ctx, "pages.Follow", trace.WithNewRoot(), trace.WithLinks(trace.LinkFromContext(ctx)),
		trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(attribute.String("user.id", p.identity.ID)))
	defer span.End()

	topics, err := fromTopics(requested)
	if err != nil {
		span.SetAttributes(attribute.Bool("pages.refused", true))

		return nil, err
	}
	span.SetAttributes(attribute.StringSlice("update.topics", topicNames(topics)))

	// Subscribed before the checks: who may read a topic can change in between, and that ends the subscription
	subscription, err := p.updates.Subscribe(topics...)
	if err != nil {
		return nil, err
	}
	for _, topic := range topics {
		if err := p.checkTopic(ctx, topic); err != nil {
			subscription.Close()
			if refused := new(refusal); errors.As(err, &refused) {
				span.SetAttributes(attribute.Bool("pages.refused", true))
			} else {
				xtrace.Fail(span, err)
			}

			return nil, err
		}
	}
	PagesLogger.From(ctx).Debug("page follows", "topics", topicNames(topics))

	return subscription, nil
}

// checkTopic returns a [*refusal] when the user may not do the call the topic is read with.
func (p *page) checkTopic(ctx context.Context, topic updates.Topic) error {
	jwt := authentication.JWTContext{Valid: true, Claims: p.identity.Claims}

	switch topic.Kind {
	case updates.KindScene, updates.KindMessages: // As SceneService.GetActive and EventApiService.ListMessages
		if !jwt.IsAuthenicatedWithRole(roles.GM) {
			return &refusal{pagesv1.RefusalCode_REFUSAL_CODE_PERMISSION_DENIED, errNeedsGM}
		}

		return nil
	case updates.KindJournal: // As JournalService.List
		err := p.campaigns.CheckVisible(ctx, jwt, topic.CampaignID)
		if code, ok := refusalCodes[connect.CodeOf(err)]; ok && err != nil {
			return &refusal{code, err}
		}

		return err
	}

	return &refusal{pagesv1.RefusalCode_REFUSAL_CODE_INVALID_ARGUMENT, errUnknownTopic}
}

// notFollowing tells the page why it follows nothing.
func (p *page) notFollowing(ctx context.Context, err error) {
	refused := new(refusal)
	switch {
	case errors.As(err, &refused):
		PagesLogger.From(ctx).Info("refused to follow", "code", refused.code, "error", err)
		_ = p.send(ctx, &pagesv1.ServerMessage{Action: &pagesv1.ServerMessage_Refused{
			Refused: &pagesv1.Refused{Code: refused.code, Message: err.Error()},
		}}) // It fails when the page is gone
	case ctx.Err() != nil: // The page is gone, or follows something else
	case errors.Is(err, updates.ErrShuttingDown):
		p.close(ctx, cwebsocket.StatusGoingAway, err.Error())
	default:
		PagesLogger.From(ctx).Error("could not check what a page may follow", "error", err)
		p.close(ctx, cwebsocket.StatusInternalError, "could not check the topics")
	}
}

// tell sends which topics changed, until ctx or the subscription ends or the page is gone.
func (p *page) tell(ctx context.Context, subscription *updates.Subscription) error {
	err := p.send(ctx, &pagesv1.ServerMessage{Action: &pagesv1.ServerMessage_Following{Following: &pagesv1.Following{}}})
	for err == nil {
		var changed []updates.Topic
		changed, err = p.next(ctx, subscription)
		switch {
		case err != nil:
		case len(changed) == 0:
			err = p.send(ctx, &pagesv1.ServerMessage{Action: &pagesv1.ServerMessage_StillThere{StillThere: &pagesv1.StillThere{}}})
		default:
			err = p.signal(ctx, changed)
		}
	}

	return err
}

// next returns the topics that changed, or none when nothing did for so long that the page needs a sign of life.
func (p *page) next(ctx context.Context, subscription *updates.Subscription) ([]updates.Topic, error) {
	quiet, cancel := context.WithTimeout(ctx, p.keepAlive)
	defer cancel()

	changed, err := subscription.Next(quiet)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		return nil, nil
	}

	return changed, err
}

// signal tells the page which topics changed. A trace of its own, as in subscribe.
func (p *page) signal(ctx context.Context, changed []updates.Topic) error {
	ctx, span := tracer.Start(ctx, "updates.Signal", trace.WithNewRoot(), trace.WithLinks(trace.LinkFromContext(ctx)),
		trace.WithAttributes(attribute.StringSlice("update.topics", topicNames(changed))))
	defer span.End()

	err := p.send(ctx, &pagesv1.ServerMessage{Action: &pagesv1.ServerMessage_Changed{
		Changed: &pagesv1.Changed{Topics: toTopics(changed)},
	}})
	if err != nil {
		xtrace.Fail(span, err)
	}

	return err
}

// send writes a message. It doesn't end with ctx, as a message that is written halfway ends the connection.
func (p *page) send(ctx context.Context, msg *pagesv1.ServerMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pageWriteTimeout)
	defer cancel()

	return p.conn.Write(ctx, cwebsocket.MessageBinary, data)
}

// close ends the connection, which ends read.
func (p *page) close(ctx context.Context, code cwebsocket.StatusCode, reason string) {
	if err := p.conn.Close(code, reason); err != nil {
		PagesLogger.From(ctx).Debug("could not close the websocket properly", "error", err)
	}
}
