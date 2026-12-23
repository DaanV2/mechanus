# Tasks

## 1. Rules in handlers

- [ ] 1.1 Move the journal limits to `journals.Service` and the character art rule to `characters.Service`, with tests of the services
- [ ] 1.2 Move the role rules, and the password change with its sign out, to `UserService`. Give a new user's password as an argument: it is now passed as plain text in `models.User.PasswordHash`
- [ ] 1.3 Move the password check and the attempt limiter of the login to `application`; an unknown user still costs a password comparison

## 2. Shared tokens

- [ ] 2.1 Move `SharedToken`, its errors and the reference rules of `scenestore/tokens.go` to `engine/scenes`
- [ ] 2.2 Add the port and service in `application`; `infrastructure/transport` no longer imports `scenestore`

## 3. Character images

- [ ] 3.1 Give the campaign and character access check one place that returns plain errors, used by the gRPC handlers and the HTTP upload
- [ ] 3.2 Run `just server checks` and the business rules tests

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
