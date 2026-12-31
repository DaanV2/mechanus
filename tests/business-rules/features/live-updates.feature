@campaigns @scenes
Feature: Live updates
  Some of the rules of docs/openspec/changes/push-changes-to-pages/specs/live-updates/spec.md, checked against a
  running server. Each rule below has the name of a requirement in that spec.

  Background:
    Given a campaign owned by the owner
    And the member plays in the campaign

  Rule: Updates say what changed, not how

    Scenario Outline: The <actor> tries to follow the <topic>
      When the <actor> tries to follow the <topic>
      Then the page is told <outcome>

      Examples:
        | actor    | topic   | outcome           |
        | gm       | scene   | following         |
        | member   | scene   | permission_denied |
        | owner    | scene   | permission_denied |
        | outsider | scene   | permission_denied |
        | gm       | journal | following         |
        | member   | journal | following         |
        | gm       | messages | following         |
        | member   | messages | permission_denied |
        # To someone outside the campaign it doesn't exist
        | outsider | journal | not_found         |

  Rule: Updates end with access

    Scenario: A member who left tries to follow the journal
      When the member leaves the campaign
      And the member tries to follow the journal
      Then the page is told not_found
