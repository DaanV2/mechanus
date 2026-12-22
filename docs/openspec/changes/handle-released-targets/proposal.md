# Proposal

## Why

Milestone M4 (The room comes alive). When a scene change leaves a target without an instruction (`Transition.Released`), its device keeps whatever it was doing; there is no defined behaviour. Dropping a live adjustment of a custom target that only some variants instruct releases it too. Switching to a campaign without an active scene, or deleting the campaign being played, leaves every target without an instruction as well, and the room keeps showing the previous campaign. An info board left like this no longer follows the journal, so an entry hidden after the switch stays on screen.

## What Changes

- Defined behaviour for released targets: screens go blank, music stops, lights and custom devices keep their last instruction
- A room setting per device to override that with reset, stop or keep

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-control`: defines what happens to targets a new scene or variant no longer instructs

## Impact

- scene transitions, output drivers, room file (a new device setting)
