@scenes
Feature: Bars and conditions
  Some of the rules of the game-primitives spec, checked against a running server. Each rule below has the name of a
  requirement in that spec. Who sees which value is checked by the server's component tests, as it needs the scene being
  played, which the scenarios share.

  Background:
    Given a campaign owned by the owner
    And the member plays in the campaign

  Rule: Resource bars

    Scenario Outline: The <actor> defines the bars of a campaign
      When the <actor> tries to define the bars of the campaign
      Then the request is <outcome>

      Examples:
        | actor  | outcome           |
        | gm     | allowed           |
        | admin  | allowed           |
        | owner  | permission_denied |
        | member | permission_denied |

  Rule: Changing values

    Scenario Outline: The <actor> starts the next round
      When the <actor> tries to start the next round
      Then the request is permission_denied

      Examples:
        | actor  |
        | member |
        | owner  |
