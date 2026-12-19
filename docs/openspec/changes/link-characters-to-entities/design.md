# Design

## Decisions

- **The GM links entities during play.** `SetEntityCharacter` stores the character on the entity's `scenes.EntityState`, not in the authored config: scene files are read-only and characters only exist in the database.
- **Players manage their own characters, GMs manage every character.** A member creates characters for themselves; a GM can also create one for another member. The owner or a GM renames and deletes.
- **Characters outlive membership.** Removing a player from a campaign keeps their characters.

## Open Questions

None.
