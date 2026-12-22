package grpc

import (
	"encoding/json"
	"time"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	"google.golang.org/protobuf/types/known/durationpb"
)

// Conversions between the authored configuration and its messages. Every field of a file has to be carried both ways,
// saving replaces the file.

func toSceneConfig(cfg *scenes.Config) *scenesv1.SceneConfig {
	result := &scenesv1.SceneConfig{
		Id:             cfg.ID,
		Name:           cfg.Name,
		Description:    cfg.Description,
		CampaignId:     cfg.CampaignID,
		Instructions:   toInstructionsConfig(cfg.Instructions),
		DefaultVariant: cfg.DefaultVariant,
		Presets:        convertMap(cfg.Presets, toPresetList),
	}
	for i := range cfg.Entities {
		e := &cfg.Entities[i]
		result.Entities = append(result.Entities, &scenesv1.EntityConfig{
			Id: e.ID, Kind: toEntityKind(e.Kind), Name: e.Name, Hidden: e.Hidden, Token: e.Token, CharacterToken: e.CharacterToken,
		})
	}
	for _, t := range cfg.Tokens {
		result.Tokens = append(result.Tokens, &scenesv1.TokenConfig{Id: t.ID, Name: t.Name, Looks: fromLooks(t.Looks)})
	}
	for _, v := range cfg.Variants {
		result.Variants = append(result.Variants, &scenesv1.VariantConfig{
			Id: v.ID, Name: v.Name, Tags: v.Tags, Instructions: toInstructionsConfig(v.Instructions),
		})
	}

	return result
}

func fromSceneConfig(msg *scenesv1.SceneConfig) *scenes.Config {
	result := &scenes.Config{
		ID:             msg.GetId(),
		Name:           msg.GetName(),
		Description:    msg.GetDescription(),
		CampaignID:     msg.GetCampaignId(),
		Entities:       []scenes.Entity{},
		Instructions:   fromInstructionsConfig(msg.GetInstructions()),
		DefaultVariant: msg.GetDefaultVariant(),
		Presets:        convertMap(msg.GetPresets(), fromPresetList),
	}
	for _, e := range msg.GetEntities() {
		result.Entities = append(result.Entities, scenes.Entity{
			ID: e.GetId(), Kind: fromEntityKind(e.GetKind()), Name: e.GetName(), Hidden: e.GetHidden(),
			Token: e.GetToken(), CharacterToken: e.GetCharacterToken(),
		})
	}
	for _, t := range msg.GetTokens() {
		result.Tokens = append(result.Tokens, scenes.Token{ID: t.GetId(), Name: t.GetName(), Looks: toLooks(t.GetLooks())})
	}
	for _, v := range msg.GetVariants() {
		result.Variants = append(result.Variants, scenes.Variant{
			ID: v.GetId(), Name: v.GetName(), Tags: v.GetTags(), Instructions: fromInstructionsConfig(v.GetInstructions()),
		})
	}

	return result
}

func toInstructionsConfig(ins scenes.Instructions) *scenesv1.InstructionsConfig {
	return &scenesv1.InstructionsConfig{
		Screens: convertMap(ins.Screens, func(s scenes.ScreenInstruction) *scenesv1.ScreenConfig { return toScreenConfig(&s) }),
		Lights:  convertMap(ins.Lights, toLightConfig),
		Music:   convertMap(ins.Music, toMusicConfig),
		Custom: convertMap(ins.Custom, func(c scenes.CustomInstruction) *scenesv1.CustomConfig {
			return &scenesv1.CustomConfig{PayloadJson: string(c.Payload)}
		}),
	}
}

func fromInstructionsConfig(msg *scenesv1.InstructionsConfig) scenes.Instructions {
	return scenes.Instructions{
		Screens: convertMap(msg.GetScreens(), fromScreenConfig),
		Lights:  convertMap(msg.GetLights(), fromLightConfig),
		Music:   convertMap(msg.GetMusic(), fromMusicConfig),
		Custom: convertMap(msg.GetCustom(), func(c *scenesv1.CustomConfig) scenes.CustomInstruction {
			return scenes.CustomInstruction{Payload: json.RawMessage(c.GetPayloadJson())}
		}),
	}
}

func toScreenConfig(s *scenes.ScreenInstruction) *scenesv1.ScreenConfig {
	result := &scenesv1.ScreenConfig{
		View: string(s.View), Asset: s.Asset, Component: s.Component, Params: s.Params, Handout: s.Handout,
	}
	for _, o := range s.Overlays {
		result.Overlays = append(result.Overlays, &scenesv1.OverlayConfig{Kind: string(o.Kind), Component: o.Component, Params: o.Params})
	}

	return result
}

func fromScreenConfig(msg *scenesv1.ScreenConfig) scenes.ScreenInstruction {
	result := scenes.ScreenInstruction{
		View: scenes.ViewKind(msg.GetView()), Asset: msg.GetAsset(), Component: msg.GetComponent(), Params: msg.GetParams(), Handout: msg.GetHandout(),
	}
	for _, o := range msg.GetOverlays() {
		result.Overlays = append(result.Overlays, scenes.Overlay{Kind: scenes.OverlayKind(o.GetKind()), Component: o.GetComponent(), Params: o.GetParams()})
	}

	return result
}

func toLightConfig(l scenes.LightInstruction) *scenesv1.LightConfig {
	return &scenesv1.LightConfig{On: l.On, Color: l.Color, Brightness: l.Brightness, Effect: l.Effect, Fade: toDuration(l.Fade)}
}

func fromLightConfig(msg *scenesv1.LightConfig) scenes.LightInstruction {
	return scenes.LightInstruction{
		On: msg.GetOn(), Color: msg.GetColor(), Brightness: msg.GetBrightness(), Effect: msg.GetEffect(), Fade: msg.GetFade().AsDuration(),
	}
}

func toMusicConfig(m scenes.MusicInstruction) *scenesv1.MusicConfig {
	return &scenesv1.MusicConfig{
		Action: string(m.Action), Source: m.Source, Volume: m.Volume, Shuffle: m.Shuffle, Loop: m.Loop, CrossFade: toDuration(m.CrossFade),
	}
}

func fromMusicConfig(msg *scenesv1.MusicConfig) scenes.MusicInstruction {
	return scenes.MusicInstruction{
		Action: scenes.MusicAction(msg.GetAction()), Source: msg.GetSource(), Volume: msg.GetVolume(),
		Shuffle: msg.GetShuffle(), Loop: msg.GetLoop(), CrossFade: msg.GetCrossFade().AsDuration(),
	}
}

func toPresetList(presets []scenes.Preset) *scenesv1.PresetList {
	result := &scenesv1.PresetList{}
	for _, p := range presets {
		result.Presets = append(result.Presets, &scenesv1.PresetConfig{Id: p.ID, Name: p.Name, PayloadJson: string(p.Payload)})
	}

	return result
}

func fromPresetList(msg *scenesv1.PresetList) []scenes.Preset {
	result := make([]scenes.Preset, 0, len(msg.GetPresets()))
	for _, p := range msg.GetPresets() {
		result = append(result, scenes.Preset{ID: p.GetId(), Name: p.GetName(), Payload: json.RawMessage(p.GetPayloadJson())})
	}

	return result
}

func toRoomConfig(room *devices.Room) *scenesv1.RoomConfig {
	return &scenesv1.RoomConfig{
		Id:   room.ID,
		Name: room.Name,
		Devices: convertMap(room.Devices, func(d *devices.Device) *scenesv1.DeviceConfig {
			if d == nil {
				return &scenesv1.DeviceConfig{}
			}

			return &scenesv1.DeviceConfig{
				Id: d.ID, Name: d.Name, Kind: string(d.Kind), Integration: d.Integration, Config: d.Config, PlayerAccess: d.PlayerAccess,
				Touch: string(d.Touch), TouchUser: d.TouchUser, TouchRole: string(d.TouchRole),
			}
		}),
		Bindings: convertMap(room.Bindings, func(ids []string) *scenesv1.DeviceList {
			return &scenesv1.DeviceList{DeviceIds: ids}
		}),
	}
}

func fromRoomConfig(msg *scenesv1.RoomConfig) *devices.Room {
	room := devices.NewRoom(msg.GetId(), msg.GetName())
	for id, d := range msg.GetDevices() {
		room.Devices[id] = &devices.Device{
			ID: d.GetId(), Name: d.GetName(), Kind: devices.Kind(d.GetKind()), Integration: d.GetIntegration(),
			Config: d.GetConfig(), PlayerAccess: d.GetPlayerAccess(),
			Touch: devices.TouchMode(d.GetTouch()), TouchUser: d.GetTouchUser(), TouchRole: roles.Role(d.GetTouchRole()),
		}
	}
	for target, list := range msg.GetBindings() {
		room.Bindings[target] = list.GetDeviceIds()
	}

	return room
}

// toDuration leaves a zero duration out.
func toDuration(d time.Duration) *durationpb.Duration {
	if d == 0 {
		return nil
	}

	return durationpb.New(d)
}

// convertMap converts the values of a map, nil when it is empty.
func convertMap[V, R any](m map[string]V, convert func(V) R) map[string]R {
	if len(m) == 0 {
		return nil
	}
	result := make(map[string]R, len(m))
	for k, v := range m {
		result[k] = convert(v)
	}

	return result
}
