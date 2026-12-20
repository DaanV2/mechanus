# Tasks

## 1. DeviceService

- [x] 1.1 Move each `DeviceService` policy into its handler and remove it from `grpc.PolicyInterceptor`; verify existing device tests still pass
- [x] 1.2 Add tests that call each `DeviceService` method with no / wrong credentials and assert `Unauthenticated` / `PermissionDenied`

## 2. Other handlers

- [x] 2.1 Split handlers that mix checks and work into entry + private variants; verify with `just server test`
- [x] 2.2 Run `just server lint` and `just server test` and fix every reported issue

## 3. Screen WebSocket

- [ ] 3.1 Check the policy at the start of the WebSocket handler's `ServeHTTP`, before the `400` answers, and remove `http.RequirePolicy`
- [ ] 3.2 Move the `RequirePolicy` component specs to the WebSocket handler; verify the `401` / `403` answers are unchanged
- [ ] 3.3 Update docs/architecture/authentication.md
- [ ] 3.4 Run `just server lint` and `just server test` and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
