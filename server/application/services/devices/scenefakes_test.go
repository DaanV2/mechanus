package devices_test

import (
	"cmp"
	"context"
	"maps"
	"slices"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type configStore map[string]*scenes.Config

func (c configStore) GetSceneConfig(_ context.Context, id string) (*scenes.Config, error) {
	if s, ok := c[id]; ok {
		return s, nil
	}

	return nil, scenes.ErrSceneNotFound
}

func (c configStore) ListSceneConfigs(context.Context) ([]*scenes.Config, error) {
	return slices.SortedFunc(maps.Values(c), func(a, b *scenes.Config) int { return cmp.Compare(a.ID, b.ID) }), nil
}

func (configStore) ResolveSharedTokens(context.Context, *scenes.Config) {}

// campaign is the campaign the specs play.
const campaign = "campaign"

// play selects the campaign, scenes can only be activated in one.
func play(ctx context.Context, svc *appscenes.SceneService, campaignID string) {
	GinkgoHelper()
	_, err := appscenes.NewSessionHandler(svc, &appevents.SessionEvents{}).SwitchCampaign(ctx, campaignID)
	Expect(err).ToNot(HaveOccurred())
}

type stateStore struct {
	saved map[string]scenes.State // stored by value, as a database would
	saves int
	err   error // returned by every save when set

	current  string
	sessions map[string]scenes.Session
}

func (s *stateStore) CurrentCampaign(context.Context) (string, error) { return s.current, nil }

func (s *stateStore) SetCurrentCampaign(_ context.Context, id string) error {
	s.current = id

	return nil
}

func (s *stateStore) LoadSession(_ context.Context, campaignID string) (scenes.Session, error) {
	if session, ok := s.sessions[campaignID]; ok {
		return session, nil
	}

	return scenes.Session{CampaignID: campaignID}, nil
}

func (s *stateStore) SaveSession(_ context.Context, session scenes.Session) error {
	if s.sessions == nil {
		s.sessions = map[string]scenes.Session{}
	}
	s.sessions[session.CampaignID] = session

	return nil
}

func (s *stateStore) LoadSceneState(_ context.Context, campaignID, id string) (*scenes.State, error) {
	if st, ok := s.saved[campaignID+"/"+id]; ok {
		return &st, nil
	}

	return nil, scenes.ErrStateNotFound
}

func (s *stateStore) SaveSceneState(_ context.Context, campaignID string, st *scenes.State) error {
	if s.err != nil {
		return s.err
	}
	s.saved[campaignID+"/"+st.SceneID] = *st
	s.saves++

	return nil
}

type staticRoom struct{ room *devices.Room }

func (r staticRoom) CurrentRoom(context.Context) (*devices.Room, error) { return r.room, nil }
