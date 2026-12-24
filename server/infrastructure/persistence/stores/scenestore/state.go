package scenestore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
)

// currentCampaignID is the key of the only [currentCampaign] record.
const currentCampaignID = "current"

// StateStore persists the runtime state of scenes, one record per campaign and scene, the session of every
// campaign and which campaign is being played.
type StateStore struct {
	states   keyvalue.Storage[*stateRecord]
	sessions keyvalue.Storage[*sessionRecord]
	current  keyvalue.Storage[*currentCampaign]
}

// stateRecord is the state of a scene in a campaign as it is stored.
type stateRecord struct {
	CampaignID string        `json:"campaign_id"`
	State      *scenes.State `json:"state"`
}

// GetID implements keyvalue.Identifiable.
func (r *stateRecord) GetID() string {
	return stateID(r.CampaignID, r.State.SceneID)
}

func stateID(campaignID, sceneID string) string {
	return campaignID + "/" + sceneID
}

// sessionRecord is the session of a campaign as it is stored.
type sessionRecord struct {
	scenes.Session
}

// GetID implements keyvalue.Identifiable.
func (r *sessionRecord) GetID() string {
	return r.CampaignID
}

// currentCampaign is the campaign being played.
type currentCampaign struct {
	CampaignID string `json:"campaign_id"`
}

// GetID implements keyvalue.Identifiable, there is only one.
func (c *currentCampaign) GetID() string {
	return currentCampaignID
}

// NewDBStateStore creates a state store backed by the database.
func NewDBStateStore(db *persistence.DB) (*StateStore, error) {
	states, err := keyvalue.NamedDBStorage[*stateRecord](db, "scene").StateStorage()
	if err != nil {
		return nil, fmt.Errorf("scene state storage: %w", err)
	}
	sessions, err := keyvalue.NamedDBStorage[*sessionRecord](db, "session").StateStorage()
	if err != nil {
		return nil, fmt.Errorf("session storage: %w", err)
	}
	current, err := keyvalue.NamedDBStorage[*currentCampaign](db, "campaign").StateStorage()
	if err != nil {
		return nil, fmt.Errorf("current campaign storage: %w", err)
	}

	return &StateStore{states: states, sessions: sessions, current: current}, nil
}

// LoadSceneState implements appscenes.SceneStateStore.
func (s *StateStore) LoadSceneState(ctx context.Context, campaignID, sceneID string) (*scenes.State, error) {
	record, err := s.states.Get(ctx, stateID(campaignID, sceneID))
	if isNotFound(err) {
		return nil, fmt.Errorf("%q: %w", sceneID, scenes.ErrStateNotFound)
	}
	if err != nil {
		return nil, err
	}

	return record.State, nil
}

// SaveSceneState implements appscenes.SceneStateStore.
func (s *StateStore) SaveSceneState(ctx context.Context, campaignID string, state *scenes.State) error {
	return s.states.Set(ctx, &stateRecord{CampaignID: campaignID, State: state})
}

// DeleteScene implements appscenes.SceneStateStore: it removes the state every campaign has of the scene, and
// forgets it as the scene a campaign is playing.
func (s *StateStore) DeleteScene(ctx context.Context, sceneID string) error {
	for _, key := range slices.Collect(s.states.Keys(ctx)) {
		campaignID, found := strings.CutSuffix(key, "/"+sceneID)
		if !found {
			continue
		}
		record := &stateRecord{CampaignID: campaignID, State: &scenes.State{SceneID: sceneID}}
		if _, err := s.states.Delete(ctx, record); err != nil {
			return fmt.Errorf("deleting the state of campaign %q: %w", campaignID, err)
		}
	}
	for _, key := range slices.Collect(s.sessions.Keys(ctx)) {
		session, err := s.LoadSession(ctx, key)
		if err != nil {
			return fmt.Errorf("reading the session of campaign %q: %w", key, err)
		}
		if session.SceneID != sceneID {
			continue
		}
		session.SceneID = ""
		if err := s.SaveSession(ctx, session); err != nil {
			return fmt.Errorf("saving the session of campaign %q: %w", key, err)
		}
	}

	return ctx.Err()
}

// CurrentCampaign implements appscenes.SessionStore.
func (s *StateStore) CurrentCampaign(ctx context.Context) (string, error) {
	record, err := s.current.Get(ctx, currentCampaignID)
	if isNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return record.CampaignID, nil
}

// SetCurrentCampaign implements appscenes.SessionStore.
func (s *StateStore) SetCurrentCampaign(ctx context.Context, campaignID string) error {
	return s.current.Set(ctx, &currentCampaign{CampaignID: campaignID})
}

// LoadSession implements appscenes.SessionStore.
func (s *StateStore) LoadSession(ctx context.Context, campaignID string) (scenes.Session, error) {
	record, err := s.sessions.Get(ctx, campaignID)
	if isNotFound(err) {
		return scenes.Session{CampaignID: campaignID}, nil
	}
	if err != nil {
		return scenes.Session{}, err
	}

	return record.Session, nil
}

// SaveSession implements appscenes.SessionStore.
func (s *StateStore) SaveSession(ctx context.Context, session scenes.Session) error {
	return s.sessions.Set(ctx, &sessionRecord{Session: session})
}

func isNotFound(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || persistence.IsNotExist(err)
}
