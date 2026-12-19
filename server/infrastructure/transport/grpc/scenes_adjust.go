package grpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
)

// adjustment is a requested live change together with what it is logged as.
type adjustment struct {
	change scenes.Adjustment
	fields []any
}

// Adjust implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) Adjust(ctx context.Context, req *connect.Request[scenesv1.AdjustRequest]) (*connect.Response[scenesv1.AdjustResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	a, ok := fromAdjustRequest(req.Msg)
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, scenes.ErrInvalidAdjustment)
	}

	return s.adjust(ctx, jwt.Claims.User.ID, a)
}

// adjust changes a target of the active scene on behalf of the user, the caller has done the checks.
func (s *SceneServiceHandler) adjust(ctx context.Context, userID string, a adjustment) (*connect.Response[scenesv1.AdjustResponse], error) {
	logger := SceneLogger.From(ctx, "userId", userID).With(a.fields...)

	t, err := s.scenes.ApplyAdjustment(ctx, a.change)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not adjust scene", "error", err)

		return nil, failed
	}
	logger.Info("adjusted scene", "sceneId", t.To.SceneID, "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.AdjustResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// ClearAdjustment implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) ClearAdjustment(ctx context.Context, req *connect.Request[scenesv1.ClearAdjustmentRequest]) (*connect.Response[scenesv1.ClearAdjustmentResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	kind, ok := fromTargetKind(req.Msg.GetKind())
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("unknown target kind"))
	}

	return s.clearAdjustment(ctx, jwt.Claims.User.ID, kind, req.Msg.GetTarget())
}

// clearAdjustment drops the adjustment of a target on behalf of the user, the caller has done the checks.
func (s *SceneServiceHandler) clearAdjustment(ctx context.Context, userID string, kind devices.Kind, target string) (*connect.Response[scenesv1.ClearAdjustmentResponse], error) {
	logger := SceneLogger.From(ctx, "userId", userID, "kind", kind, "target", target)

	t, err := s.scenes.ClearAdjustment(ctx, kind, target)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not drop adjustment", "error", err)

		return nil, failed
	}
	logger.Info("dropped adjustment", "sceneId", t.To.SceneID, "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.ClearAdjustmentResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// fromAdjustRequest returns the requested change, false when the request holds none.
func fromAdjustRequest(req *scenesv1.AdjustRequest) (adjustment, bool) {
	switch a := req.GetAdjustment().(type) {
	case *scenesv1.AdjustRequest_Light:
		light := scenes.LightAdjustment{Target: a.Light.GetTarget(), On: a.Light.On, Brightness: a.Light.Brightness, Color: a.Light.Color}
		fields := []any{"kind", devices.KindLight, "target", light.Target}
		if light.On != nil {
			fields = append(fields, "on", *light.On)
		}
		if light.Brightness != nil {
			fields = append(fields, "brightness", *light.Brightness)
		}
		if light.Color != nil {
			fields = append(fields, "color", *light.Color)
		}

		return adjustment{change: light, fields: fields}, true
	case *scenesv1.AdjustRequest_Music:
		music := scenes.MusicAdjustment{Target: a.Music.GetTarget(), Volume: a.Music.Volume}
		fields := []any{"kind", devices.KindMusic, "target", music.Target}
		if a.Music.Action != nil {
			action := fromMusicAction(a.Music.GetAction())
			music.Action = &action
			fields = append(fields, "action", action)
		}
		if music.Volume != nil {
			fields = append(fields, "volume", *music.Volume)
		}

		return adjustment{change: music, fields: fields}, true
	case *scenesv1.AdjustRequest_PresetId:
		// The ID only: a payload is never logged
		return adjustment{change: scenes.PresetAdjustment{PresetID: a.PresetId}, fields: []any{"presetId", a.PresetId}}, true
	default:
		return adjustment{}, false
	}
}

func fromTargetKind(kind scenesv1.TargetKind) (devices.Kind, bool) {
	switch kind {
	case scenesv1.TargetKind_TARGET_KIND_LIGHT:
		return devices.KindLight, true
	case scenesv1.TargetKind_TARGET_KIND_MUSIC:
		return devices.KindMusic, true
	case scenesv1.TargetKind_TARGET_KIND_CUSTOM:
		return devices.KindCustom, true
	case scenesv1.TargetKind_TARGET_KIND_UNSPECIFIED:
	}

	return "", false
}

var musicActions = map[scenesv1.MusicAction]scenes.MusicAction{
	scenesv1.MusicAction_MUSIC_ACTION_PLAY:  scenes.MusicPlay,
	scenesv1.MusicAction_MUSIC_ACTION_PAUSE: scenes.MusicPause,
	scenesv1.MusicAction_MUSIC_ACTION_STOP:  scenes.MusicStop,
}

// fromMusicAction returns the music action, empty (and so refused) for an unspecified one.
func fromMusicAction(action scenesv1.MusicAction) scenes.MusicAction {
	return musicActions[action]
}

func toMusicAction(action scenes.MusicAction) scenesv1.MusicAction {
	for proto, a := range musicActions {
		if a == action {
			return proto
		}
	}

	return scenesv1.MusicAction_MUSIC_ACTION_UNSPECIFIED
}

// addTargets fills in what can be adjusted in the active scene.
func addTargets(active *scenesv1.ActiveScene, targets scenes.Targets) {
	for _, l := range targets.Lights {
		active.Lights = append(active.Lights, &scenesv1.LightTarget{
			Target: l.Target, On: l.Instruction.On, Color: l.Instruction.Color,
			Brightness: l.Instruction.Brightness, Adjusted: l.Adjusted,
		})
	}
	for _, m := range targets.Music {
		active.Music = append(active.Music, &scenesv1.MusicTarget{
			Target: m.Target, Action: toMusicAction(m.Instruction.Action), Source: m.Instruction.Source,
			Volume: m.Instruction.Volume, Adjusted: m.Adjusted,
		})
	}
	for _, c := range targets.Custom {
		target := &scenesv1.CustomTarget{Target: c.Target, Adjusted: c.Adjusted}
		for _, p := range c.Presets {
			target.Presets = append(target.Presets, &scenesv1.Preset{Id: p.ID, Name: p.Name, Active: p.Active})
		}
		active.Custom = append(active.Custom, target)
	}
}
