package users

import (
	"errors"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
)

var (
	// ErrNoRoles is returned when roles are set to an empty list.
	ErrNoRoles = errors.New("a user needs atleast one role")
	// ErrDeviceRole is returned when a user is given the role of paired devices.
	ErrDeviceRole = errors.New("the device role can't be given to a user")
	// ErrRemoveOwnAdmin is returned when an admin tries to remove their own admin role.
	ErrRemoveOwnAdmin = errors.New("you can't remove your own admin role")
)

// CheckRoles returns the roles actorID may give the user id, without duplicates. It returns [ErrNoRoles],
// [ErrDeviceRole], [ErrRemoveOwnAdmin] or the error of an unknown role.
func CheckRoles(actorID, id string, names []string) ([]string, error) {
	result := make([]string, 0, len(names))
	for _, name := range names {
		role, err := roles.ParseRole(name)
		if err != nil {
			return nil, err
		}
		if role == roles.Device {
			return nil, ErrDeviceRole
		}
		if !slices.Contains(result, role.String()) {
			result = append(result, role.String())
		}
	}
	if len(result) == 0 {
		return nil, ErrNoRoles
	}
	if id == actorID && !slices.Contains(result, roles.Admin.String()) {
		return nil, ErrRemoveOwnAdmin
	}

	return result, nil
}
