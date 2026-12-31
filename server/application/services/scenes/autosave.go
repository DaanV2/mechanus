package scenes

import (
	"context"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"go.opentelemetry.io/otel/trace"
)

const (
	// DefaultSaveDelay is how long after a change the state of the active scene is saved.
	DefaultSaveDelay = 2 * time.Second
	// saveTimeout ends a save that hangs: it holds the lock of the scene.
	saveTimeout = 10 * time.Second
)

var _ lifecycle.BeforeShutdown = &Autosaver{}

// Autosaver saves the state of the active scene while it is played, so a server that stops without shutting down
// loses at most the last few seconds.
//
// The first change starts the delay, later ones don't postpone it: a token that is dragged around is written once
// per delay, and also when it never comes to rest.
type Autosaver struct {
	scenes *SceneService
	delay  time.Duration

	lock    sync.Mutex
	timer   *time.Timer // Nil while no save is waiting
	stopped bool
}

// NewAutosaver creates an Autosaver for the scene being played by the service.
func NewAutosaver(scenes *SceneService, delay time.Duration) *Autosaver {
	return &Autosaver{scenes: scenes, delay: delay}
}

// SceneChanged saves the scene being played after the delay. It doesn't wait for the save.
func (a *Autosaver) SceneChanged(ctx context.Context, _ appevents.LiveChange) {
	// The save happens later, when the request of this change is long done
	a.schedule(context.WithoutCancel(ctx))
}

// BeforeShutdown implements lifecycle.BeforeShutdown: no save is started anymore, [SceneService.Exit] does the last.
func (a *Autosaver) BeforeShutdown(context.Context) error {
	a.lock.Lock()
	defer a.lock.Unlock()

	a.stopped = true
	if a.timer != nil {
		a.timer.Stop()
		a.timer = nil
	}

	return nil
}

// schedule saves after the delay, unless a save is waiting already. The context is that of the change that asked.
func (a *Autosaver) schedule(cause context.Context) {
	a.lock.Lock()
	defer a.lock.Unlock()

	if a.stopped || a.timer != nil {
		return
	}
	a.timer = time.AfterFunc(a.delay, func() { a.save(cause) })
}

func (a *Autosaver) save(cause context.Context) {
	a.lock.Lock()
	// A change made from here on may be missed by this save, so it has to schedule the next
	a.timer = nil
	stopped := a.stopped
	a.lock.Unlock()
	if stopped {
		return
	}

	ctx, cancel := context.WithTimeout(cause, saveTimeout)
	defer cancel()
	ctx, span := tracer.Start(ctx, "scenes.Autosave", trace.WithNewRoot(), trace.WithLinks(trace.LinkFromContext(cause)))
	defer span.End()

	campaignID, sceneID, err := a.scenes.saveActive(ctx)
	if sceneID == "" {
		return // No scene to save
	}
	span.SetAttributes(semconv.CampaignID.String(campaignID), semconv.SceneID.String(sceneID))
	logger := SceneLogger.From(ctx, "campaignId", campaignID, "sceneId", sceneID)
	if err != nil {
		logger.Error("could not save the state of the active scene, trying again", "error", err)
		a.schedule(cause)

		return
	}
	logger.Debug("saved the state of the active scene")
}

// saveActive stores the state of the active scene, and returns which it was. The IDs are empty without one.
func (s *SceneService) saveActive(ctx context.Context) (campaignID, sceneID string, err error) {
	// Held while writing: a save made after unlocking could overwrite a newer one, e.g. of a reset
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return "", "", nil
	}

	return s.sessions.CurrentCampaign(), s.active.ID(), s.save(ctx, s.active.State)
}
