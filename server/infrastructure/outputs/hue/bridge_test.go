package hue_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

const appKey = "secret-app-key"

// command is a PUT the pretend bridge received.
type command struct {
	Path string // Such as light/color
	Body map[string]any
}

// bridge is a pretend Hue bridge: a colour light, a white light and a plug, in a room, a zone and an area.
type bridge struct {
	server *httptest.Server

	lock       sync.Mutex
	down       bool
	hang       bool
	refuse     string // Path of commands that are refused
	warning    string // Error added to the answer of every command
	effect     string // Effect running on the colour light
	whiteState string // Connectivity of the white light
	commands   []command
}

func newBridge() *bridge {
	b := &bridge{effect: "no_effect", whiteState: "connected"}
	b.server = httptest.NewTLSServer(http.HandlerFunc(b.serve))

	return b
}

func (b *bridge) address() string {
	return strings.TrimPrefix(b.server.URL, "https://")
}

func (b *bridge) set(change func()) {
	b.lock.Lock()
	defer b.lock.Unlock()
	change()
}

func (b *bridge) received() []command {
	b.lock.Lock()
	defer b.lock.Unlock()

	return append([]command(nil), b.commands...)
}

func (b *bridge) serve(w http.ResponseWriter, r *http.Request) {
	b.lock.Lock()
	hang := b.hang
	b.lock.Unlock()
	if hang {
		<-r.Context().Done()

		return
	}

	b.lock.Lock()
	defer b.lock.Unlock()

	w.Header().Set("Content-Type", "application/json")
	switch {
	case b.down:
		w.WriteHeader(http.StatusServiceUnavailable)

		return
	case r.Header.Get("Hue-Application-Key") != appKey:
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":[{"description":"unauthorized user"}]}`))

		return
	}

	resource := strings.TrimPrefix(r.URL.Path, "/clip/v2/resource/")
	if r.Method == http.MethodPut {
		raw, _ := io.ReadAll(r.Body)
		body := map[string]any{}
		_ = json.Unmarshal(raw, &body)
		b.commands = append(b.commands, command{Path: resource, Body: body})
		if v2, ok := body["effects_v2"].(map[string]any); ok && resource == "light/color" {
			b.effect, _ = v2["action"].(map[string]any)["effect"].(string)
		}
		if resource == b.refuse {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"errors":[{"description":"internal error"}]}`))

			return
		}
		errs := "[]"
		if b.warning != "" {
			errs = `[{"description":"` + b.warning + `"}]`
			w.WriteHeader(http.StatusMultiStatus)
		}
		_, _ = w.Write([]byte(`{"data":[],"errors":` + errs + `}`))

		return
	}

	var data string
	switch resource {
	case "light":
		data = `[
			{"id":"color","owner":{"rid":"dev-color","rtype":"device"},"metadata":{"name":"Desk"},
			 "dimming":{"brightness":50},"color":{},
			 "color_temperature":{"mirek_schema":{"mirek_minimum":153,"mirek_maximum":500}},
			 "effects_v2":{"status":{"effect":"` + b.effect + `","effect_values":["no_effect","candle","fire"]}}},
			{"id":"white","owner":{"rid":"dev-white","rtype":"device"},"metadata":{"name":"Hall"},
			 "dimming":{"brightness":50},
			 "color_temperature":{"mirek_schema":{"mirek_minimum":200,"mirek_maximum":454}}},
			{"id":"plug","owner":{"rid":"dev-plug","rtype":"device"},"metadata":{"name":"Plug"}}
		]`
	case "zigbee_connectivity":
		data = `[
			{"id":"z1","owner":{"rid":"dev-color","rtype":"device"},"status":"connected"},
			{"id":"z2","owner":{"rid":"dev-white","rtype":"device"},"status":"` + b.whiteState + `"}
		]`
	case "room":
		data = `[
			{"id":"room","metadata":{"name":"Living room"},
			 "children":[{"rid":"dev-color","rtype":"device"},{"rid":"dev-white","rtype":"device"}],
			 "services":[{"rid":"room-grouped","rtype":"grouped_light"}]},
			{"id":"empty","metadata":{"name":"Empty"},"children":[],"services":[{"rid":"g","rtype":"grouped_light"}]}
		]`
	case "zone":
		data = `[{"id":"zone","metadata":{"name":"Table"},"children":[{"rid":"white","rtype":"light"}],
			"services":[{"rid":"zone-grouped","rtype":"grouped_light"}]}]`
	case "entertainment_configuration":
		data = `[{"id":"area","metadata":{"name":"TV"},
			"light_services":[{"rid":"color","rtype":"light"},{"rid":"white","rtype":"light"}]}]`
	default:
		w.WriteHeader(http.StatusNotFound)

		return
	}
	_, _ = w.Write([]byte(`{"errors":[],"data":` + data + `}`))
}
