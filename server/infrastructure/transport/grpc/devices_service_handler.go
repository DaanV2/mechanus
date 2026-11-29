package grpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	devicesv1 "github.com/DaanV2/mechanus/server/proto/devices/v1"
	"github.com/DaanV2/mechanus/server/proto/devices/v1/devicesv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ devicesv1connect.DeviceServiceHandler = &DeviceServiceHandler{}

const (
	DeviceLogger logging.Prefixed = "grpc-devices"
)

// DeviceServiceHandler lets devices pair and keep their tokens fresh, and admins manage the devices.
// Every procedure first checks who is calling against its [authentication.Policy]: a credential that isn't accepted
// is refused on all of them, also on those that need none.
type DeviceServiceHandler struct {
	identities *authentication.IdentityResolver
	devices    *application.DeviceService
}

// NewDeviceServiceHandler creates a new DeviceServiceHandler.
func NewDeviceServiceHandler(identities *authentication.IdentityResolver, deviceService *application.DeviceService) *DeviceServiceHandler {
	return &DeviceServiceHandler{
		identities: identities,
		devices:    deviceService,
	}
}

// Pair implements devicesv1connect.DeviceServiceHandler. It needs no credential, a device that pairs has none yet.
func (h *DeviceServiceHandler) Pair(ctx context.Context, req *connect.Request[devicesv1.PairRequest], stream *connect.ServerStream[devicesv1.PairResponse]) error {
	if _, err := requirePolicy(ctx, h.identities, req.Header(), authentication.PolicyAnonymous); err != nil {
		return err
	}

	deviceID := req.Header().Get(authentication.DeviceIDHeader)
	hardware := devices.ParseHardwareType(req.Header().Get(authentication.DeviceTypeHeader))

	return h.pair(ctx, deviceID, hardware, stream)
}

// pair streams the pairing events to the device until it is paired, the caller has done the checks.
func (h *DeviceServiceHandler) pair(ctx context.Context, deviceID string, hardware devices.HardwareType, stream *connect.ServerStream[devicesv1.PairResponse]) error {
	err := h.devices.Pair(ctx, deviceID, hardware, func(event application.PairingEvent) error {
		return stream.Send(toPairResponse(event))
	})

	return h.toError(ctx, err)
}

// Refresh implements devicesv1connect.DeviceServiceHandler. It needs no credential, the refresh token is in the request.
func (h *DeviceServiceHandler) Refresh(ctx context.Context, req *connect.Request[devicesv1.RefreshDeviceRequest]) (*connect.Response[devicesv1.RefreshDeviceResponse], error) {
	if _, err := requirePolicy(ctx, h.identities, req.Header(), authentication.PolicyAnonymous); err != nil {
		return nil, err
	}

	return h.refresh(ctx, req.Msg.GetToken())
}

// refresh exchanges the refresh token for new device tokens, the caller has done the checks.
func (h *DeviceServiceHandler) refresh(ctx context.Context, token string) (*connect.Response[devicesv1.RefreshDeviceResponse], error) {
	tokens, err := h.devices.Refresh(ctx, token)
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&devicesv1.RefreshDeviceResponse{Tokens: toDeviceTokens(tokens)}), nil
}

// Confirm implements devicesv1connect.DeviceServiceHandler, for admins.
func (h *DeviceServiceHandler) Confirm(ctx context.Context, req *connect.Request[devicesv1.ConfirmPairingRequest]) (*connect.Response[devicesv1.ConfirmPairingResponse], error) {
	admin, err := requirePolicy(ctx, h.identities, req.Header(), authentication.PolicyRole(roles.Admin))
	if err != nil {
		return nil, err
	}

	return h.confirm(ctx, req.Msg.GetCode(), req.Msg.GetName(), admin.ID)
}

// confirm pairs the device showing the code on behalf of the admin, the caller has done the checks.
func (h *DeviceServiceHandler) confirm(ctx context.Context, code, name, adminID string) (*connect.Response[devicesv1.ConfirmPairingResponse], error) {
	device, err := h.devices.Confirm(ctx, code, name, adminID)
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&devicesv1.ConfirmPairingResponse{Device: toDevice(device)}), nil
}

// List implements devicesv1connect.DeviceServiceHandler, for admins.
func (h *DeviceServiceHandler) List(ctx context.Context, req *connect.Request[devicesv1.ListDevicesRequest]) (*connect.Response[devicesv1.ListDevicesResponse], error) {
	if _, err := requirePolicy(ctx, h.identities, req.Header(), authentication.PolicyRole(roles.Admin)); err != nil {
		return nil, err
	}

	return h.list(ctx)
}

// list returns the paired and connected devices, the caller has done the checks.
func (h *DeviceServiceHandler) list(ctx context.Context) (*connect.Response[devicesv1.ListDevicesResponse], error) {
	list, err := h.devices.List(ctx)
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	result := make([]*devicesv1.Device, 0, len(list))
	for _, info := range list {
		device := &devicesv1.Device{
			Id:        info.ID,
			Name:      info.Name,
			Hardware:  info.Hardware,
			Target:    info.Target,
			Paired:    info.Paired,
			Connected: info.Connected,
		}
		if info.Paired {
			device.PairedAt = timestamppb.New(info.PairedAt)
			device.LastSeenAt = timestamppb.New(info.LastSeenAt)
		}
		result = append(result, device)
	}

	return connect.NewResponse(&devicesv1.ListDevicesResponse{Devices: result}), nil
}

// Revoke implements devicesv1connect.DeviceServiceHandler, for admins.
func (h *DeviceServiceHandler) Revoke(ctx context.Context, req *connect.Request[devicesv1.RevokeDeviceRequest]) (*connect.Response[devicesv1.RevokeDeviceResponse], error) {
	if _, err := requirePolicy(ctx, h.identities, req.Header(), authentication.PolicyRole(roles.Admin)); err != nil {
		return nil, err
	}

	return h.revoke(ctx, req.Msg.GetId())
}

// revoke un-pairs the device, the caller has done the checks.
func (h *DeviceServiceHandler) revoke(ctx context.Context, id string) (*connect.Response[devicesv1.RevokeDeviceResponse], error) {
	if err := h.devices.Revoke(ctx, id); err != nil {
		return nil, h.toError(ctx, err)
	}

	DeviceLogger.From(ctx).Info("device revoked", "deviceId", id)

	return connect.NewResponse(&devicesv1.RevokeDeviceResponse{}), nil
}

// Bind implements devicesv1connect.DeviceServiceHandler, for admins.
func (h *DeviceServiceHandler) Bind(ctx context.Context, req *connect.Request[devicesv1.BindDeviceRequest]) (*connect.Response[devicesv1.BindDeviceResponse], error) {
	if _, err := requirePolicy(ctx, h.identities, req.Header(), authentication.PolicyRole(roles.Admin)); err != nil {
		return nil, err
	}

	return h.bind(ctx, req.Msg.GetId(), req.Msg.GetTarget())
}

// bind binds the device to the target of the room, the caller has done the checks.
func (h *DeviceServiceHandler) bind(ctx context.Context, id, target string) (*connect.Response[devicesv1.BindDeviceResponse], error) {
	device, err := h.devices.Bind(ctx, id, target)
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	DeviceLogger.From(ctx).Info("device bound", "deviceId", id, "target", target)

	return connect.NewResponse(&devicesv1.BindDeviceResponse{Device: toDevice(device)}), nil
}

// toError maps the errors of the device service to connect errors.
func (h *DeviceServiceHandler) toError(ctx context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeCanceled, err) // The device left, nothing to report
	case errors.Is(err, application.ErrDeviceIDInvalid),
		errors.Is(err, application.ErrDeviceNameInvalid),
		errors.Is(err, application.ErrDeviceTargetInvalid):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, application.ErrPairingCodeInvalid):
		return connect.NewError(connect.CodeFailedPrecondition, application.ErrPairingCodeInvalid)
	case errors.Is(err, application.ErrTooManyPairingAttempts), errors.Is(err, application.ErrPairingBusy):
		return connect.NewError(connect.CodeResourceExhausted, err)
	case errors.Is(err, application.ErrPairingReplaced):
		return connect.NewError(connect.CodeAborted, err)
	case errors.Is(err, application.ErrPairingStopped):
		return connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, application.ErrDeviceTokenInvalid):
		return connect.NewError(connect.CodeUnauthenticated, application.ErrDeviceTokenInvalid)
	case errors.Is(err, devices.ErrDeviceNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	}

	DeviceLogger.From(ctx).Error("device service error", "error", err)

	return connect.NewError(connect.CodeInternal, err)
}

func toPairResponse(event application.PairingEvent) *devicesv1.PairResponse {
	if event.Tokens != nil {
		return &devicesv1.PairResponse{Event: &devicesv1.PairResponse_Tokens{Tokens: toDeviceTokens(event.Tokens)}}
	}

	return &devicesv1.PairResponse{Event: &devicesv1.PairResponse_Code{Code: &devicesv1.PairingCode{
		Code:      event.Code,
		ExpiresAt: timestamppb.New(event.ExpiresAt),
	}}}
}

func toDeviceTokens(tokens *authentication.TokenPair) *devicesv1.DeviceTokens {
	return &devicesv1.DeviceTokens{
		Token:        tokens.Access,
		Type:         authentication.DeviceTokenType,
		RefreshToken: tokens.Refresh,
	}
}

func toDevice(device *models.Device) *devicesv1.Device {
	return &devicesv1.Device{
		Id:         device.ID,
		Name:       device.Name,
		Hardware:   device.Hardware,
		Target:     device.Target,
		Paired:     true,
		PairedAt:   timestamppb.New(device.PairedAt),
		LastSeenAt: timestamppb.New(device.LastSeenAt),
	}
}
