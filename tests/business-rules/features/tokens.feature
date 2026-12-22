@scenes
Feature: Tokens
  Some of the rules of docs/openspec/specs/tokens/spec.md and asset-management/spec.md, checked against a
  running server. Each rule below has the name of a requirement in those specs.

  Background:
    Given a campaign owned by the owner
    And the member plays in the campaign
    And the member has a character

  Rule: Edit a character's token

    Scenario Outline: The <actor> changes the token
      When the <actor> tries to change the token of the character
      Then the request is <outcome>

      Examples:
        | actor    | outcome           |
        | member   | allowed           |
        | gm       | allowed           |
        | admin    | allowed           |
        | owner    | permission_denied |
        | outsider | not_found         |

  Rule: Images of a character

    Scenario Outline: The <actor> looks at the images
      When the <actor> tries to list the images of the character
      Then the request is <outcome>

      Examples:
        | actor    | outcome           |
        | member   | allowed           |
        | gm       | allowed           |
        | owner    | permission_denied |
        | outsider | not_found         |

  Rule: Edit shared tokens in the app

    Scenario Outline: The <actor> asks for the shared tokens
      When the <actor> tries to list the shared tokens
      Then the request is <outcome>

      Examples:
        | actor  | outcome           |
        | gm     | allowed           |
        | admin  | allowed           |
        | member | permission_denied |
