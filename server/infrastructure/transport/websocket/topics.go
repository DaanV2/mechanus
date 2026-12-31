package websocket

import (
	"errors"
	"slices"

	"connectrpc.com/connect"

	"github.com/DaanV2/mechanus/server/application/services/updates"
	pagesv1 "github.com/DaanV2/mechanus/server/proto/pages/v1"
)

// maxTopics is more than any page follows.
const maxTopics = 16

var (
	errNoTopics     = errors.New("expecting 1 to 16 topics")
	errUnknownTopic = errors.New("unknown topic")
	errNeedsGM      = errors.New("expecting at least a gm role")
)

// refusalCodes are the connect errors that are a refusal, any other is a failure of the server.
var refusalCodes = map[connect.Code]pagesv1.RefusalCode{
	connect.CodeInvalidArgument:  pagesv1.RefusalCode_REFUSAL_CODE_INVALID_ARGUMENT,
	connect.CodeNotFound:         pagesv1.RefusalCode_REFUSAL_CODE_NOT_FOUND,
	connect.CodePermissionDenied: pagesv1.RefusalCode_REFUSAL_CODE_PERMISSION_DENIED,
}

// refusal is why a page may not follow its topics.
type refusal struct {
	code pagesv1.RefusalCode
	err  error
}

func (r *refusal) Error() string { return r.err.Error() }

func (r *refusal) Unwrap() error { return r.err }

// fromTopics returns the topics that are asked for, each once. The error is a [*refusal].
func fromTopics(topics []*pagesv1.Topic) ([]updates.Topic, error) {
	if len(topics) == 0 || len(topics) > maxTopics {
		return nil, &refusal{pagesv1.RefusalCode_REFUSAL_CODE_INVALID_ARGUMENT, errNoTopics}
	}

	result := make([]updates.Topic, 0, len(topics))
	for _, t := range topics {
		var topic updates.Topic
		switch v := t.GetTopic().(type) {
		case *pagesv1.Topic_Scene:
			topic = updates.Scene()
		case *pagesv1.Topic_Journal:
			topic = updates.Journal(v.Journal.GetCampaignId())
		case *pagesv1.Topic_Messages:
			topic = updates.Messages()
		default:
			return nil, &refusal{pagesv1.RefusalCode_REFUSAL_CODE_INVALID_ARGUMENT, errUnknownTopic}
		}
		if !slices.Contains(result, topic) {
			result = append(result, topic)
		}
	}

	return result, nil
}

func toTopics(topics []updates.Topic) []*pagesv1.Topic {
	result := make([]*pagesv1.Topic, 0, len(topics))
	for _, topic := range topics {
		switch topic.Kind {
		case updates.KindScene:
			result = append(result, &pagesv1.Topic{Topic: &pagesv1.Topic_Scene{Scene: &pagesv1.SceneTopic{}}})
		case updates.KindJournal:
			result = append(result, &pagesv1.Topic{Topic: &pagesv1.Topic_Journal{Journal: &pagesv1.JournalTopic{CampaignId: topic.CampaignID}}})
		case updates.KindMessages:
			result = append(result, &pagesv1.Topic{Topic: &pagesv1.Topic_Messages{Messages: &pagesv1.MessagesTopic{}}})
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
