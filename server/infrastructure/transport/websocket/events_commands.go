package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	cwebsocket "github.com/coder/websocket"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

// The codes of a refused or failed command.
const (
	codeInvalid   = "invalid"
	codeForbidden = "forbidden"
	codeNotFound  = "not_found"
	codeState     = "failed_precondition"
	codeInternal  = "internal"
)

// command is a message of a client.
type command struct {
	Type string          `json:"type"`
	ID   string          `json:"id"` // Repeated in the answer
	Data json.RawMessage `json:"data"`
}

// The answers to a command.
type (
	commandResult struct {
		ID           string   `json:"id,omitempty"`
		DeviceErrors []string `json:"deviceErrors,omitempty"`
	}
	commandError struct {
		ID      string `json:"id,omitempty"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
)

// The data of the commands.
type (
	activateData struct {
		Scene   string `json:"scene"`
		Variant string `json:"variant"`
	}
	adjustData struct {
		Preset     string   `json:"preset"`
		Kind       string   `json:"kind"`
		Target     string   `json:"target"`
		On         *bool    `json:"on"`
		Brightness *float64 `json:"brightness"`
		Color      *string  `json:"color"`
		Action     *string  `json:"action"`
		Volume     *float64 `json:"volume"`
	}
	messageData struct {
		Text string `json:"text"`
	}
)

var (
	errBadCommand     = errors.New("could not read the command")
	errUnknownCommand = errors.New("unknown command")
	errMissingScope   = errors.New("the token misses the scope")
)

// commandScopes says which commands exist, and the scope each one needs.
var commandScopes = map[string]string{
	"scenes.activate":         eventapi.ScopeScenesExecute,
	"scenes.set-variant":      eventapi.ScopeScenesExecute,
	"scenes.adjust":           eventapi.ScopeScenesExecute,
	"scenes.clear-adjustment": eventapi.ScopeScenesExecute,
	"messages.send":           eventapi.ScopeMessagesExecute,
}

// read does what the client asks for, one command at a time, until the connection ends.
func (c *eventClient) read(ctx context.Context) {
	for {
		kind, data, err := c.conn.Read(ctx)
		if err != nil {
			EventsLogger.From(ctx).Debug("could not read from the client, it is gone", "error", err)

			return
		}
		if kind != cwebsocket.MessageText {
			c.close(ctx, cwebsocket.StatusUnsupportedData, "only text messages are supported")

			return
		}
		select {
		case <-c.sub.Ended(): // Revoked: nothing is done for it anymore
			return
		default:
		}
		if err := c.answer(ctx, data); err != nil {
			EventsLogger.From(ctx).Debug("could not answer the client, it is gone", "error", err)

			return
		}
	}
}

// answer does one command and tells the client how it went. A trace of its own, linked to the connection.
func (c *eventClient) answer(ctx context.Context, data []byte) error {
	var cmd command
	if err := json.Unmarshal(data, &cmd); err != nil {
		return c.send(ctx, eventapi.Event{Type: "error", Data: commandError{Code: codeInvalid, Message: errBadCommand.Error()}})
	}
	scope, known := commandScopes[cmd.Type]
	if !known {
		return c.send(ctx, eventapi.Event{Type: "error", Data: commandError{ID: cmd.ID, Code: codeInvalid, Message: errUnknownCommand.Error()}})
	}

	ctx, span := tracer.Start(context.WithoutCancel(ctx), "eventapi.Command", trace.WithNewRoot(),
		trace.WithLinks(trace.LinkFromContext(ctx)), trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attribute.String("event_api.command", cmd.Type), attribute.String("event_api.token.id", c.token.ID)))
	defer span.End()
	logger := EventsLogger.From(ctx, "command", cmd.Type)

	// The check of the command: before its data is even read
	if !c.token.Scopes.Has(scope) {
		logger.Info("refused a command", "missingScope", scope)

		return c.send(ctx, eventapi.Event{Type: "error", Data: commandError{ID: cmd.ID, Code: codeForbidden, Message: fmt.Sprintf("%s %s", errMissingScope, scope)}})
	}

	change, err := c.execute(ctx, cmd)
	if err != nil {
		code := commandCode(err)
		message := err.Error()
		if code == codeInternal {
			xtrace.Fail(span, err)
			logger.Error("could not do a command", "error", err)
			message = "could not do the command"
		} else {
			logger.Info("refused a command", "error", err)
		}

		return c.send(ctx, eventapi.Event{Type: "error", Data: commandError{ID: cmd.ID, Code: code, Message: message}})
	}
	logger.Info("did a command", "deviceErrors", len(change.DeviceErrors))

	result := commandResult{ID: cmd.ID}
	for _, deviceErr := range change.DeviceErrors {
		result.DeviceErrors = append(result.DeviceErrors, deviceErr.Error())
	}

	return c.send(ctx, eventapi.Event{Type: "result", Data: result})
}

// execute does the command, the caller has done the checks.
func (c *eventClient) execute(ctx context.Context, cmd command) (appscenes.Change, error) {
	var none appscenes.Change
	switch cmd.Type {
	case "scenes.activate", "scenes.set-variant":
		var data activateData
		if err := decode(cmd.Data, &data); err != nil {
			return none, err
		}
		if cmd.Type == "scenes.set-variant" {
			return c.scenes.SetVariant(ctx, data.Variant)
		}

		return c.scenes.Activate(ctx, data.Scene, data.Variant)
	case "scenes.adjust", "scenes.clear-adjustment":
		var data adjustData
		if err := decode(cmd.Data, &data); err != nil {
			return none, err
		}
		if cmd.Type == "scenes.clear-adjustment" {
			return c.scenes.ClearAdjustment(ctx, devices.Kind(data.Kind), data.Target)
		}
		adjustment, err := data.adjustment()
		if err != nil {
			return none, err
		}

		return c.scenes.ApplyAdjustment(ctx, adjustment)
	case "messages.send":
		var data messageData
		if err := decode(cmd.Data, &data); err != nil {
			return none, err
		}

		return none, c.messages.Send(ctx, &c.token, data.Text)
	}

	return none, errUnknownCommand
}

func (d *adjustData) adjustment() (scenes.Adjustment, error) {
	switch {
	case d.Preset != "":
		return scenes.PresetAdjustment{PresetID: d.Preset}, nil
	case devices.Kind(d.Kind) == devices.KindLight:
		return scenes.LightAdjustment{Target: d.Target, On: d.On, Brightness: d.Brightness, Color: d.Color}, nil
	case devices.Kind(d.Kind) == devices.KindMusic:
		return scenes.MusicAdjustment{Target: d.Target, Action: (*scenes.MusicAction)(d.Action), Volume: d.Volume}, nil
	}

	return nil, scenes.ErrInvalidAdjustment
}

func decode(data json.RawMessage, into any) error {
	if err := json.Unmarshal(data, into); err != nil {
		return errBadCommand
	}

	return nil
}

// commandCode tells what went wrong, as the gRPC handlers of the scenes do.
func commandCode(err error) string {
	switch {
	case errors.Is(err, scenes.ErrSceneNotFound), errors.Is(err, scenes.ErrVariantNotFound),
		errors.Is(err, scenes.ErrTargetNotFound), errors.Is(err, scenes.ErrPresetNotFound):
		return codeNotFound
	case errors.Is(err, errBadCommand), errors.Is(err, scenestore.ErrInvalidID), errors.Is(err, scenes.ErrInvalidAdjustment),
		errors.Is(err, eventapi.ErrMessageInvalid):
		return codeInvalid
	case errors.Is(err, appscenes.ErrNoActiveScene), errors.Is(err, appscenes.ErrNoCampaign):
		return codeState
	}

	return codeInternal
}
