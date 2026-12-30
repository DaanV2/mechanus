# Design

## Context

See docs/architecture/authentication.md ("Where security checks go"). The interceptor checks a route policy before the handler runs, so the handler cannot apply per-resource rules.

## Decisions

- Entry function validates (auth, role, ownership, input) then calls the private variant; internal callers use the private variant directly
- Authentication is the first thing an entry function checks, and whichever error comes first is the answer. An error from before the handler runs, such as a request ConnectRPC can't decode, therefore wins over a credential error
- `UserService.Get` now checks the caller before the message: an anonymous call without an ID gets `Unauthenticated` instead of `InvalidArgument`
- `DeviceService` handlers apply their `authentication.Policy` with `grpc.requirePolicy`, not `grpc.requireRole`: it keeps refusing invalid credentials on the anonymous procedures, and answers a paired device on an admin procedure with `PermissionDenied`
- `grpc.PolicyInterceptor` had no other users and is removed. Its default of denying a procedure without a policy is replaced by a component spec that fails when a `DeviceService` procedure has no authorization specs
- Consequence of checking in the handler: a `Pair` request that can't be decoded now gets the decoding error even with an invalid credential, as ConnectRPC decodes a server stream's request before calling the handler. Nothing runs and nothing is returned beyond that error
- The screen WebSocket's policy moves into its handler too: `ServeHTTP` does every access check of a screen connection (policy, device ID, screen access). The `401` / `403` answers stay the same, and the policy is still checked before the `400` ones. The pages WebSocket, added after this change was written, used `http.RequirePolicy` too and moved the same way (`role:viewer`). `http.RequirePolicy` then has no user and is removed, as are `authentication.ContextWithIdentity` / `IdentityFromContext`, which only carried its result to the handlers
