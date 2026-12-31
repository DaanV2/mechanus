package hue

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/openhue/openhue-go"
)

// kind is the type of Hue resource a light of the provider stands for.
type kind string

const (
	kindLight kind = "light"
	kindRoom  kind = "room"
	kindZone  kind = "zone"
	kindArea  kind = "entertainment_area"
)

// member is what is needed to tell one light what to do.
type member struct {
	id        string
	light     lights.Light
	mirekMin  int
	mirekMax  int
	effectsV2 bool
	effects   bool // Whether an effect is running
}

// target is a light the provider lists: a single light, or a group of them.
type target struct {
	kind    kind
	light   lights.Light
	grouped string   // ID of the grouped light of a room or zone
	members []string // IDs of the lights, the light itself for a single one
}

// inventory is everything the bridge has, as it was last read.
type inventory struct {
	targets map[string]*target
	members map[string]*member
}

// fetch reads the lights and groups of the bridge.
func fetch(ctx context.Context, client *openhue.ClientWithResponses) (*inventory, error) {
	lightsResp, err := client.GetLightsWithResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing lights: %w", err)
	}
	if lightsResp.JSON200 == nil {
		return nil, fmt.Errorf("listing lights: %w", failed(lightsResp.StatusCode(), lightsResp.Body))
	}
	zigbee, err := client.GetZigbeeConnectivitiesWithResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing connectivity: %w", err)
	}
	if zigbee.JSON200 == nil {
		return nil, fmt.Errorf("listing connectivity: %w", failed(zigbee.StatusCode(), zigbee.Body))
	}
	rooms, err := client.GetRoomsWithResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	if rooms.JSON200 == nil {
		return nil, fmt.Errorf("listing rooms: %w", failed(rooms.StatusCode(), rooms.Body))
	}
	zones, err := client.GetZonesWithResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing zones: %w", err)
	}
	if zones.JSON200 == nil {
		return nil, fmt.Errorf("listing zones: %w", failed(zones.StatusCode(), zones.Body))
	}
	areas, err := client.GetEntertainmentConfigurationsWithResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing entertainment areas: %w", err)
	}
	if areas.JSON200 == nil {
		return nil, fmt.Errorf("listing entertainment areas: %w", failed(areas.StatusCode(), areas.Body))
	}

	// Connectivity belongs to the device a light is part of
	unreachable := map[string]bool{}
	for _, z := range zigbee.JSON200.Data {
		unreachable[z.Owner.Rid] = z.Status != nil && *z.Status != openhue.Connected
	}

	inv := &inventory{targets: map[string]*target{}, members: map[string]*member{}}
	byDevice := map[string][]string{}
	for i := range lightsResp.JSON200.Data {
		l := &lightsResp.JSON200.Data[i]
		m := toMember(l, !unreachable[l.Owner.Rid])
		inv.members[l.Id] = m
		inv.targets[l.Id] = &target{kind: kindLight, light: m.light, members: []string{l.Id}}
		byDevice[l.Owner.Rid] = append(byDevice[l.Owner.Rid], l.Id)
	}

	inv.addGroups(kindRoom, rooms.JSON200.Data, byDevice)
	inv.addGroups(kindZone, zones.JSON200.Data, byDevice)
	for i := range areas.JSON200.Data {
		area := &areas.JSON200.Data[i]
		if area.LightServices == nil {
			continue
		}
		var members []string
		for _, service := range *area.LightServices {
			members = append(members, service.Rid)
		}
		name := ""
		if area.Metadata != nil && area.Metadata.Name != nil {
			name = *area.Metadata.Name
		}
		inv.addTarget(&target{kind: kindArea, members: members}, area.Id, name)
	}

	return inv, nil
}

// failed is the error for an answer without the expected content.
func failed(status int, body []byte) error {
	if _, err := checkResponse(status, body); err != nil {
		return err
	}

	return fmt.Errorf("%w: %d %s without data", ErrBridge, status, http.StatusText(status))
}

// addGroups adds the rooms or zones that have lights. A room holds devices, a zone holds lights.
func (inv *inventory) addGroups(k kind, groups []openhue.RoomGet, byDevice map[string][]string) {
	for i := range groups {
		group := &groups[i]
		grouped := ""
		for _, service := range group.Services {
			if service.Rtype == openhue.ResourceIdentifierRtypeGroupedLight {
				grouped = service.Rid
			}
		}
		if grouped == "" {
			continue
		}
		var members []string
		for _, child := range group.Children {
			if child.Rtype == openhue.ResourceIdentifierRtypeLight {
				members = append(members, child.Rid)
			} else {
				members = append(members, byDevice[child.Rid]...)
			}
		}
		inv.addTarget(&target{kind: k, grouped: grouped, members: members}, group.Id, group.Metadata.Name)
	}
}

// addTarget adds a group, which can do what any of its lights can do. Groups without lights are left out.
func (inv *inventory) addTarget(t *target, id, name string) {
	var members []string
	group := lights.Light{ID: id, Name: name}
	for _, memberID := range t.members {
		m, ok := inv.members[memberID]
		if !ok {
			continue
		}
		members = append(members, memberID)
		group.Reachable = group.Reachable || m.light.Reachable
		for _, c := range m.light.Capabilities {
			// A grouped light has no effects, the lights of an area are told one by one
			if c == lights.CapabilityEffects && t.kind != kindArea {
				continue
			}
			if !group.Has(c) {
				group.Capabilities = append(group.Capabilities, c)
			}
		}
		if t.kind == kindArea {
			group.Effects = append(group.Effects, m.light.Effects...)
		}
	}
	if len(members) == 0 {
		return
	}
	slices.Sort(group.Effects)
	group.Effects = slices.Compact(group.Effects)
	t.members, t.light = members, group
	inv.targets[id] = t
}

// describe returns every target as "kind id name", sorted, to tell the user what can be named in a room file.
func (inv *inventory) describe() []string {
	all := make([]string, 0, len(inv.targets))
	for id, t := range inv.targets {
		all = append(all, fmt.Sprintf("%s %s %q", t.kind, id, t.light.Name))
	}
	slices.SortFunc(all, strings.Compare)

	return all
}

// toMember reads what a light can do.
func toMember(l *openhue.LightGet, reachable bool) *member {
	m := &member{
		id:       l.Id,
		light:    lights.Light{ID: l.Id, Name: l.Metadata.Name, Reachable: reachable},
		mirekMin: defaultMirekMin,
		mirekMax: defaultMirekMax,
	}
	if l.Dimming != nil {
		m.light.Capabilities = append(m.light.Capabilities, lights.CapabilityBrightness, lights.CapabilityFade)
	}
	if l.Color != nil {
		m.light.Capabilities = append(m.light.Capabilities, lights.CapabilityColor)
	}
	if ct := l.ColorTemperature; ct != nil {
		m.light.Capabilities = append(m.light.Capabilities, lights.CapabilityColorTemperature)
		if s := ct.MirekSchema; s != nil && s.MirekMinimum != nil && s.MirekMaximum != nil {
			m.mirekMin, m.mirekMax = *s.MirekMinimum, *s.MirekMaximum
		}
	}

	var values *[]openhue.SupportedEffects
	var status *openhue.SupportedEffects
	switch {
	case l.EffectsV2 != nil && l.EffectsV2.Status != nil:
		m.effectsV2 = true
		values, status = l.EffectsV2.Status.EffectValues, l.EffectsV2.Status.Effect
	case l.Effects != nil:
		values, status = l.Effects.EffectValues, l.Effects.Status
	}
	if values != nil {
		for _, effect := range *values {
			if effect != openhue.NoEffect {
				m.light.Effects = append(m.light.Effects, string(effect))
			}
		}
	}
	if len(m.light.Effects) > 0 {
		m.light.Capabilities = append(m.light.Capabilities, lights.CapabilityEffects)
	}
	m.effects = status != nil && *status != openhue.NoEffect

	return m
}
