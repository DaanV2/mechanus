# Authentication

Mechanus uses JWT (JSON Web Tokens) for user authentication. Tokens are signed with server-managed RSA-2048 keys using the RS512 algorithm (RSA + SHA-512). Devices (TVs, tablets, other screen clients) authenticate with a device token obtained by pairing — see "Device authentication" below.

## JWT flow

```ascii
Client                                   Server
  │                                        │
  │── LoginService.Login ─────────────────►│  credentials (username + password)
  │                                        │  rate limit per username, verify password hash
  │                                        │  create a new session (JTI) for the user
  │                                        │  sign an access token (scope "*") and a
  │                                        │  refresh token (scope "refresh"), same JTI
  │◄──────── access + refresh token ───────│
  │                                        │
  │── ConnectRPC request ─────────────────►│  Authorization: Bearer <access token>
  │                                        │  parse JWT → kid → public key
  │                                        │  verify signature, exp / nbf (5 min leeway), aud, iss
  │                                        │  check the JTI belongs to the user and isn't revoked
  │◄────── response ───────────────────────│
  │                                        │
  │── LoginService.Refresh ───────────────►│  refresh token (only scope "refresh" is accepted)
  │◄──────── new access + refresh token ───│  same JTI, user's current roles
  │                                        │
  │── LoginService.Logout ────────────────►│  revoke the session's JTI
```

### Client behaviour

The browser client (`client/src/lib/authentication/session.ts`) stores the access token in the `access-token` cookie (`Bearer <jwt>`) and the refresh token in the `refresh-token` cookie. Both cookies get a `Max-Age` matching their token's expiry, and `Secure` when the page was served over HTTPS. Before every ConnectRPC request it refreshes the access token when it expires within a minute, and on an `Unauthenticated` answer it refreshes once and retries. A token whose `exp` passed doesn't count as logged in.

### Error codes

Handlers answer `Unauthenticated` when a request needs a user but has no valid access token (none, malformed, expired, revoked or refresh-only) — the client should refresh or log in again — and `PermissionDenied` when the user is known but lacks the role (`grpc.requireRole`). The `Authenticator` interceptor itself never rejects a request: it only puts the claims, and whether they are valid, on the context.

## JWT claims

Every token contains:

| Field               | Description                                                                                   |
| ------------------- | --------------------------------------------------------------------------------------------- |
| `sub`               | User ID                                                                                       |
| `jti`               | JWT ID — links the token to a revocable `JTI` (session) record in the database                 |
| `iss` / `aud`       | Both set to `mechanus`                                                                        |
| `iat`, `nbf`, `exp` | Issued at, not-before (−1 min), expires at (`auth.access-token-duration` / `auth.refresh-token-duration`) |
| `user.id`           | User ID (redundant with `sub`, kept for convenience)                                          |
| `user.name`         | Username                                                                                      |
| `user.roles`        | Array of role strings — role changes reach the token on the next refresh                      |
| `user.campaigns`    | Array of campaign IDs the user has access to                                                  |
| `grant`             | How the token was obtained: `"password"` (login), `"pairing"` (device) or `"refresh"`         |
| `scope`             | What the token may be used for: `"*"` (everything) or `"refresh"` (only `Refresh` / `Logout`). Device tokens have `"device"` or `"device-refresh"`, see "Device authentication" |

## Configuration

| Flag / env                                                     | Default | Description                                                              |
| -------------------------------------------------------------- | ------- | ------------------------------------------------------------------------ |
| `auth.access-token-duration` / `AUTH_ACCESS_TOKEN_DURATION`    | `1h`    | Lifetime of an access token                                              |
| `auth.refresh-token-duration` / `AUTH_REFRESH_TOKEN_DURATION`  | `168h`  | Lifetime of a refresh token; a session not refreshed in this time ends   |
| `auth.device-token-duration` / `AUTH_DEVICE_TOKEN_DURATION`    | `8h`    | Lifetime of a device access token                                        |
| `auth.device-refresh-token-duration` / `AUTH_DEVICE_REFRESH_TOKEN_DURATION` | `720h` | Lifetime of a device refresh token; a device unused for this long has to pair again |
| `auth.key-rotation` / `AUTH_KEY_ROTATION`                      | `720h`  | How often a new signing key is generated, `0` disables rotation          |
| `auth.signup-enabled` / `AUTH_SIGNUP_ENABLED`                  | `false` | Let anyone call `UserService.Create`; otherwise only admins can          |
| `auth.invite-duration` / `AUTH_INVITE_DURATION`                  | `168h`  | How long an invite link stays valid when the admin picks no duration, at most 30 days |
| `server.tls.cert` + `server.tls.key` / `SERVER_TLS_CERT` + `SERVER_TLS_KEY` | — | Serve HTTPS with these PEM files                              |
| `server.trust-proxy-headers` / `SERVER_TRUST_PROXY_HEADERS`   | `false` | Apply `X-Forwarded-Proto` / `-Host` / `-For` of a reverse proxy in front of the server, see "Reverse proxy" below |

## Accounts

- `UserService.Create` requires the admin role unless `auth.signup-enabled` is on (the dev / test compose files turn it on).
- Admins create accounts and change roles on the users page (`/users`).
- Roles are one ranking, each including the ones below: `admin` > `operator` > `gm` > `user` > `viewer`. The `gm` role runs the game: the whole `SceneService`, `AssetService` and asset uploads, inviting players, seeing every campaign, editing it or its players and deleting it, and opening every screen.
- `InviteService` (GM) hands out single use invite links (`/users/signup?invite=<id>`, also shown as a QR code on `/users/invites`). The invite ID is a random UUID and the secret part of the link; an invite expires after the chosen duration (default `auth.invite-duration`, capped at 30 days) and can be revoked. An invite can name a campaign, which the new account joins on sign-up. Only admins list and revoke the invites of others. `InviteService.Check` and `InviteService.Accept` need no login: accepting creates an account with the `user` role and uses up the invite. The invite is claimed before the account is created, so concurrent accepts can't both succeed; when the account can't be created (username taken) the invite stays usable. Unknown, expired, used and revoked invites all give the same answer.
- `UserService.ResetPassword` (admin) revokes every session of the user.
- `UserService.ChangePassword` (the user, needs the current password) revokes every other session of the user, keeping the one that made the call.
- `UserService.SetRoles` (admin) replaces a user's roles; an admin can't remove their own admin role, and the `device` role of paired devices can't be given to a user.
- `LoginService.Login` locks a username out for 15 minutes after 5 failed attempts (in memory, per server), and compares against a dummy hash when the username doesn't exist, so an unknown username takes as long as a wrong password.

## RSA key management

Keys are generated as RSA key pairs and persisted via `infrastructure/persistence/stores/keyvalue`, with their creation time in the PEM headers. They are stored as secrets: encrypted with a key that is not in the database (`infrastructure/secrets`, `keyvalue.SecretDBStorage`, see [secrets](../configuration/config-file.md#secrets)). `components.BuildServer` prepares the stored secrets before anything reads them, and a new type of secret has to be listed in `components/secrets.go`. The `KeyManager` loads all keys from storage on startup (`AfterInitialize` lifecycle hook) and caches them in memory.

Each key has a `kid` (key ID) stored in the JWT header. On validation the server looks up the public key by `kid`, so tokens signed with an older key stay valid as long as that key is still in storage.

`KeyManager.GetSigningKey` signs with the newest key (ties broken on the `kid`), generating one when there is none or when the newest is older than `auth.key-rotation`. A key is deleted once it stopped signing longer ago than the longest token lifetime, so every token it signed has expired. API tokens of the event API live up to 2 years, so keys are kept that long. Keys stored before creation times were tracked start their rotation period at the next startup.

## JTI (session) revocation

Every token is tied to a `JTI` database record (`infrastructure/persistence/models.JTI`), one per login session. A JTI record has:

- `ID` — UUID, used as the JWT `jti` claim
- `UserID` — the user it belongs to
- `Revoked` — boolean flag
- `UpdatedAt` — touched on every refresh

On validation, after the signature and time checks pass, the server fetches the JTI record and rejects the token if it belongs to another user or `Revoked = true`. Revoking a JTI signs out that one session (both its access and refresh tokens) right away; `JTIService.RevokeUser` signs out all sessions of a user.

Long-lived screen WebSocket connections of a user or paired device are closed (status 1008) when their access token expires, and when a periodic check (`server.websocket.session-check-interval`, default 1 minute) finds the session revoked. The browser client refreshes its access token before every (re)connect (`WebsocketHandler.open`), so a screen reconnects as the same user after such a close. A refresh that fails because of the network (or because the page was left) keeps the tokens; only a refresh the server refuses logs the user out.

The WebSockets that tell a page [what changed](./communication/updates.md) close in the same two cases, with the same check (`authentication.SessionWatcher`), and the page connects again with a refreshed token. When a player is removed from a campaign, or it is deleted, everyone who follows its journal is checked again, and refused if they may no longer read it.

Both WebSockets only accept a browser page from the host name of the server itself, on any port (`websocket.accept`): the settings for CORS don't apply to a WebSocket, and a browser would send the cookie with the token along for another site.

On startup `JWTService.Cleanup` deletes revoked JTIs and JTIs not refreshed within the longest token lifetime. The JTI of an API token is never refreshed, it has an expiry of its own and is kept until then.

API tokens ([event API](../api/events.md)) are JWTs with the scope `api`, of which the subject is the token's database record. That record holds what the token may do. They are refused everywhere else, and revoking one closes its connections right away.

## Where security checks go

Security policies are enforced in the message handler, not in an interceptor. The exported entry function does the checks (who may call, is the message valid), and a private variant of the same name does the actual work:

```go
// Create checks who may call and whether the message is valid.
func (u *UserServiceHandler) Create(ctx context.Context, req *connect.Request[usersv1.CreateAccountRequest]) (*connect.Response[usersv1.CreateAccountResponse], error) {
	if !u.options.SignupEnabled {
		if _, err := requireRole(ctx, roles.Admin); err != nil {
			return nil, err
		}
	}

	username, password := req.Msg.GetUsername(), req.Msg.GetPassword()
	if username == "" || password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidUserPassword)
	}

	return u.create(ctx, username, password)
}

// create makes the account, the caller has done the checks.
func (u *UserServiceHandler) create(ctx context.Context, username, password string) (*connect.Response[usersv1.CreateAccountResponse], error) {
```

Authentication comes first: check who is calling before looking at the message. Whichever error comes first is the answer, so a caller who isn't allowed normally learns that, and nothing about their message. An error from before the handler runs, such as a request ConnectRPC can't decode, still comes first.

Code that has already done the checks calls the private variant. A handler that does nothing besides its checks and returning what they looked up (`CampaignService.Get`) needs none.

Handlers check who is calling with:

| Check                                    | Used by                                                  | A credential that isn't accepted |
| ---------------------------------------- | -------------------------------------------------------- | -------------------------------- |
| `grpc.requireRole`, `grpc.requireAuthenticated` | services only users call; reads the claims the `Authenticator` put on the context | counts as no credential          |
| `grpc.requirePolicy`                     | `DeviceService`, which devices and anonymous callers use too; resolves the identity from the request headers and applies an `authentication.Policy` | is refused, also on a procedure that needs no credential |
| `authentication.Policy` in the handler   | the asset upload and both WebSockets      | is refused                       |

Interceptors can put who is calling on the context, but don't decide whether the call may proceed. So nothing guards a new procedure until its handler does. The component specs of `DeviceService` go through every procedure in its proto definition, and fail when one has no authorization specs.

## Device authentication

> **Status**: implemented, on the screen WebSocket and `DeviceService`. The other ConnectRPC services only know users (`grpc.requireRole`, see "Where security checks go" above) and keep treating an invalid token as no token, see "Error codes" above: login and refresh have to work with a stale token around.

### Optional authentication, enforced per route

Authentication on the WebSocket (and on device-facing ConnectRPC routes) is **optional at connect time and enforced per route**. Every connection is first resolved to an identity (`authentication.IdentityResolver`), then the route's policy (`authentication.Policy`) decides whether that identity may proceed:

| Identity         | Resolved from                                              | Roles            |
| ---------------- | ---------------------------------------------------------- | ---------------- |
| User             | `Authorization: Bearer <jwt>` (user JWT, `scope: "*"`); browsers use the `mechanus.bearer.<jwt>` subprotocol or the `access-token` cookie, see [communication.md](./communication/websocket.md#browser-credentials) | the user's roles |
| Paired device    | `Authorization: Device <device token>` (issued by pairing); browsers use the `mechanus.device.<jwt>` subprotocol. Takes precedence over a user JWT | `device`         |
| Anonymous device | no credential, only the device identity headers            | none             |

A credential that is present but invalid (bad signature, expired, revoked, an unknown `Authorization` scheme) is **rejected** with `401`, never downgraded to anonymous, on every route including `anonymous` ones — otherwise the client cannot tell "log in / pair again" from "not allowed". The scope keeps the two kinds of token apart: a device token doesn't pass as a user, a user JWT doesn't pass as a device, and refresh tokens pass as neither.

Both WebSockets apply theirs at the start of the handler's `ServeHTTP`, before anything else is checked: screens are `device`, the pages WebSocket is `role:viewer`. Every `DeviceService` handler applies its own with `grpc.requirePolicy` before doing anything else: `Pair` and `Refresh` are `anonymous`, `Confirm`, `List`, `Revoke` and `Bind` are `role:admin`. The asset upload checks the `gm` role in its own handler and ignores cookies. ConnectRPC answers `Unauthenticated` for `401` and `PermissionDenied` for `403`. One difference follows from checking in the handler: ConnectRPC reads the request before it calls the handler, so a `Pair` request that can't be decoded is answered with the decoding error, whatever its credential.

| Policy        | Accepts                                   | Example                                    |
| ------------- | ----------------------------------------- | ------------------------------------------ |
| `anonymous`   | any identity, including anonymous devices | device pairing                             |
| `device`      | paired devices and users                  | screen WebSocket for room devices          |
| `user`        | users only                                | GM / player screens                        |
| `role:<role>` | users holding that role                   | admin actions such as confirming a pairing |

No identity on a route that needs one → `401 Unauthorized`; identity present but not allowed → `403 Forbidden`. The per-screen access check (`screens.ConnectionInfo.CanAccess`) runs after the route policy. Screens belong to the room: GMs and admins open every screen, other users only the screen devices the room file marks with `player_access: true`, and a device only its own screen (screen ID = device ID); anything else gets `403 Forbidden`. The screen WebSocket has the `device` policy, so a device has to be paired before it can show anything: the device view (`/views/devices/`) sends a browser without credentials to the pairing page.

### Device identity headers

Every device connection identifies itself, authenticated or not:

| Header          | Query fallback | Description                                                                                   |
| --------------- | -------------- | --------------------------------------------------------------------------------------------- |
| `X-Device-ID`   | `deviceId`     | Stable device identifier, generated by the device on first start and persisted locally (UUID) |
| `X-Device-Type` | `deviceType`   | Kind of client: `screen`, `table`, `tablet`, `phone`, `desktop`, `other`; unknown values are stored as `other`          |

Browsers cannot set custom headers on `new WebSocket(...)`, so browser clients send the query parameters instead; the server reads the header first and falls back to the query parameter. For a paired device the device ID inside the token is authoritative: a mismatching `X-Device-ID` is rejected with `401`.

The device ID and type are kept in the connection's session info (`screens.ConnectionInfo`, next to the user ID, roles and connection type), added to the connection's logger / trace attributes, and used to list connected devices on the devices page. `X-Device-Type` is client-reported metadata, separate from `devices.DeviceType` (which only says whether a connection is a user or a device).

### Pairing

A new device has no credential. Pairing turns it into a paired device with a short code the admin types in:

```ascii
Device (/devices/pair)              Server                          Admin (/devices)
  │                                   │                                    │
  │── start pairing (anonymous) ─────►│  X-Device-ID, X-Device-Type        │
  │                                   │  generate 4-digit code             │
  │◄──────── code "4821" ─────────────│  (single use, short expiry)        │
  │                                   │                                    │
  │  shows  4 8 2 1  full screen      │                                    │
  │                                   │◄── confirm "4821" + name ──────────│  admin role
  │                                   │  look up device ID for the code    │
  │                                   │  register device, issue token      │
  │◄──────── device token ────────────│──────────── paired ───────────────►│
  │                                   │                                    │
  │  store token, reconnect with      │                                    │
  │  Authorization: Device <token>    │                                    │
```

- The code is 4 digits, single use, bound to the device ID that requested it, and only valid while the device's pairing stream is open, for at most 5 minutes; the server pushes a new code over the stream when it expires. A device starting over ends its old stream (`Aborted`).
- With only 10 000 possible codes, confirm attempts are rate limited: a wrong code can't be tied to one device, so 5 wrong codes by an admin within a minute replace every open code and refuse further attempts by that admin until the minute is over (`ResourceExhausted`). At most 64 devices can pair at once, as the route needs no login and every open code makes a guess more likely to hit.
- Confirming requires an admin; the admin names the device, and that name is shown on the devices page and when binding the device to a room target.
- Transport: the device side is a ConnectRPC server stream (`DeviceService.Pair`, `anonymous` route, device identity from the headers above) that streams codes and ends with the device tokens. The browser sends no cookies on it, so a stale login on the same browser doesn't get pairing rejected.
- Tokens: pairing issues a device access token (JWT with `sub` = device ID, scope `device`, backed by a JTI, 8 h) and a device refresh token (scope `device-refresh`, 30 days); the device refreshes on its own with `DeviceService.Refresh` (`anonymous` route, the token is in the request). The browser keeps them in `localStorage` (`#lib/devices/credentials.ts`), apart from the login of any user on that browser.
- Revoking on the devices page (`DeviceService.Revoke`) revokes the JTI, forgets the device and closes its connections with status 1008; the device's refresh gets refused, so it forgets its tokens and drops back to the pairing page. A device unused for more than 30 days has to pair again. Pairing a device that is already paired revokes its old session and keeps its target.

### Registration

Pairing registers the device in the database (`models.Device`) under the stable ID it generated itself. `DeviceService.Bind` binds it to a target of the room; `devices.Service.Room` wraps the authored room store and merges these bindings into the room when it is read, adding the device as a `screen` device if the room file doesn't list it. The room file itself stays read only. A new binding applies the next time a scene instructs its devices. `DeviceService.List` shows the paired devices and, from the screen connections, which are connected; a device connected through a logged in user without being paired is listed as not paired.

## Token validation summary

1. Parse JWT, extract `kid` from header
2. Look up RSA public key by `kid`
3. Verify signature, only RS512 is accepted
4. Check `exp` (required), `nbf`, `iat`, `iss`, `aud`, with a 5-minute leeway on the time claims (`JWT_LEEWAY`)
5. Fetch `JTI` record; confirm `UserID` matches and `Revoked = false`
6. The caller checks the `scope`: the API and WebSocket only accept `"*"` for a user and `"device"` for a device, the [event API](../api/events.md) only `"api"`, `LoginService.Refresh` only `"refresh"`, `DeviceService.Refresh` only `"device-refresh"`

## Reverse proxy

When Mechanus runs behind a reverse proxy that terminates TLS, enable `server.trust-proxy-headers`. The server then takes the scheme from `X-Forwarded-Proto`, the host from `X-Forwarded-Host` (the WebSocket upgrade compares the `Origin` against it) and the client address from the first `X-Forwarded-For` entry, for logs and traces. Only enable it when every request goes through the proxy, otherwise clients can spoof these headers. Cookies get `Secure` from the browser's own `location.protocol`, so they are already right behind a proxy.
