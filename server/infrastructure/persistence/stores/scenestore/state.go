package scenestore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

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

// LoadSceneState implements application.SceneStateStore.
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

// SaveSceneState implements application.SceneStateStore.
func (s *StateStore) SaveSceneState(ctx context.Context, campaignID string, state *scenes.State) error {
	return s.states.Set(ctx, &stateRecord{CampaignID: campaignID, State: state})
}

// CurrentCampaign implements application.SessionStore.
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

// SetCurrentCampaign implements application.SessionStore.
func (s *StateStore) SetCurrentCampaign(ctx context.Context, campaignID string) error {
	return s.current.Set(ctx, &currentCampaign{CampaignID: campaignID})
}

// LoadSession implements application.SessionStore.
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

// SaveSession implements application.SessionStore.
func (s *StateStore) SaveSession(ctx context.Context, session scenes.Session) error {
	return s.sessions.Set(ctx, &sessionRecord{Session: session})
}

func isNotFound(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || persistence.IsNotExist(err)
}
