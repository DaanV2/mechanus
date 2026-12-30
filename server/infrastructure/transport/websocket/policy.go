package websocket

import (
	"errors"
	"net/http"

	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

// requirePolicy resolves who opens the connection and applies the policy to them. A credential that isn't accepted
// gets a 401, even under an anonymous policy. So does no identity where one is needed, an identity that isn't
// allowed gets a 403. It returns false when it has answered the request.
func requirePolicy(w http.ResponseWriter, r *http.Request, identities *authentication.IdentityResolver, policy authentication.Policy) (*authentication.Identity, bool) {
	identity, err := identities.Resolve(r.Context(), r.Header)
	if err != nil {
		logging.From(r.Context()).Info("rejected credential", "policy", policy, "error", err)
		http.Error(w, "Could not authenticate: "+err.Error(), http.StatusUnauthorized)

		return nil, false
	}

	if err := policy.Authorize(identity); err != nil {
		status := http.StatusForbidden
		if errors.Is(err, authentication.ErrIdentityRequired) {
			status = http.StatusUnauthorized
		}
		logging.From(r.Context()).Info("route policy denied", "policy", policy, "identity", identity.Kind, "error", err)
		http.Error(w, err.Error(), status)

		return nil, false
	}

	return identity, true
}
