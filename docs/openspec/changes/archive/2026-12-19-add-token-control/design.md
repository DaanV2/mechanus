# Design

## Decisions

- **The GM needs no listing.** GMs and admins may move every token. `controlled_by` only holds the other users, so a player never outranks the GM.
- **Linking pre-fills the owner.** Linking an entity to a character adds the character's owner to `controlled_by`, and changing or removing the link takes the previous owner out. The GM can remove the owner while the link stays (charmed, unconscious).
- **Any account can be given control.** `UserService.List` is open to GMs, without roles.
- **The check is in `SceneService`.** `MoveControlledEntity` checks control and lock under the same lock as the move. An unknown entity is reported as not controlled, so hidden entity IDs can't be probed.
- **A refused move is undone on the client.** The server only answers with an `ActionError`, on which the screen redraws from its last state.

## Open Questions

None.
