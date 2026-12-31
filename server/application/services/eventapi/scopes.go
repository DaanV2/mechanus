package eventapi

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Resource is what a scope is about.
type Resource string

// The resources of the event API.
const (
	ResourceScenes     Resource = "scenes"
	ResourceCampaigns  Resource = "campaigns"
	ResourceCharacters Resource = "characters"
	ResourceJournals   Resource = "journals"
	ResourceSessions   Resource = "sessions"
	ResourceMessages   Resource = "messages"
)

const (
	// ScopeAllEvents allows receiving the events of every resource.
	ScopeAllEvents = "*:events"
	// ScopeScenesExecute allows changing the scene being played.
	ScopeScenesExecute = "scenes:execute"
	// ScopeMessagesExecute allows sending messages to the GM.
	ScopeMessagesExecute = "messages:execute"
)

// ErrScopeInvalid is returned for a scope that doesn't exist, or no scopes at all.
var ErrScopeInvalid = errors.New("unknown or missing scope")

// EventScope is the scope that allows receiving the events of the resource.
func EventScope(resource Resource) string {
	return string(resource) + ":events"
}

var knownScopes = []string{
	ScopeAllEvents,
	EventScope(ResourceScenes), EventScope(ResourceCampaigns), EventScope(ResourceCharacters),
	EventScope(ResourceJournals), EventScope(ResourceSessions), EventScope(ResourceMessages),
	ScopeScenesExecute, ScopeMessagesExecute,
}

// Scopes is what a token may do.
type Scopes []string

// ParseScopes checks the scopes and returns them sorted, each once. The error wraps [ErrScopeInvalid].
func ParseScopes(scopes []string) (Scopes, error) {
	if len(scopes) == 0 {
		return nil, ErrScopeInvalid
	}
	for _, scope := range scopes {
		if !slices.Contains(knownScopes, scope) {
			return nil, fmt.Errorf("%w: %q", ErrScopeInvalid, scope)
		}
	}
	result := slices.Clone(scopes)
	slices.Sort(result)

	return slices.Compact(result), nil
}

// Has reports whether the scope was granted.
func (s Scopes) Has(scope string) bool {
	return slices.Contains(s, scope)
}

// Receives reports whether events of the resource may be received.
func (s Scopes) Receives(resource Resource) bool {
	return s.Has(ScopeAllEvents) || s.Has(EventScope(resource))
}

// String returns the scopes separated by spaces, as they are stored.
func (s Scopes) String() string {
	return strings.Join(s, " ")
}
