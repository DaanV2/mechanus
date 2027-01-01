# Design

## Context

Primitives are resource bars and conditions on entities. Definitions live with the campaign, values with the character or the scene state. See proposal.md for scope.

## Decisions

- No rules engine and no dice: values are entered by people, the system only tracks and shows them
- A GM "next round" action lowers every condition counter in the active scene; `add-initiative-tracker` can trigger the same action later. A character who is not in that scene keeps their counter
- The values of an entity linked to a character (bars and conditions) belong to the character, so they follow it into the next scene. Those of other entities (NPCs, enemies) are part of scene state
- The GM may change any value. A player may change the conditions, and the bars they can see, of entities they control
- Bar and condition definitions are per campaign. A condition picks an icon from a set that ships with the client
- Shared screens never show owner-only or GM-only bars
- Deleting a definition drops the values made with it
- Portraits in the `entities` overlay use the entity's token, no separate art
- No free-form stats, for any entity
- Conditions are seen by whoever sees the entity
- Screens only ever get what everyone may see (bars with visibility everyone, and conditions), so screen state needs no filtering per viewer. A player reads their own owner-only bars, and changes values, through a panel on the screen view backed by `PrimitiveService`, which returns only the entities the caller controls
- A separate `primitives` service writes values: character values in a database transaction without the scene lock, as the hooks of a change lead back to it; those of other entities through `SceneService`
- Definitions get IDs from the server. Values are filtered against the current definitions when read, so deleting one needs no sweep of saved states
- On battle maps the bars and conditions travel with the token, so fog hides them together; other views get a roster of the visible entities
