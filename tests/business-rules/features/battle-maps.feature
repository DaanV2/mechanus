@scenes
Feature: Battle maps
  Some of the rules of docs/openspec/specs/battle-maps/spec.md, checked against a running server.
  Each rule below has the name of a requirement in that spec.

  Rule: Touch lock

    # Only refusals: locking changes the scene being played, which the other scenarios share
    Scenario Outline: The <actor> tries to lock the touch screens
      When the <actor> tries to lock the touch screens
      Then the request is permission_denied

      Examples:
        | actor  |
        | member |
        | owner  |
