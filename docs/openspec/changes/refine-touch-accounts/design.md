# Design

## Open Questions

- **Other roles.** Should `touch_role` accept `player` (any token some player controls), for a table all players share? Today it takes one account or the GM.
- **Naming the account.** `touch_user` takes an account ID, which `users.v1.UserService/List` returns but the app does not show. Should it take a username instead?
