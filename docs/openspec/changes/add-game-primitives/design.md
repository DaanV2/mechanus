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
