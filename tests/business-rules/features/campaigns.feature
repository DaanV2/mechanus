@campaigns
Feature: Campaigns
  Some of the rules of docs/openspec/specs/campaigns/spec.md, checked against a running server.
  Each rule below has the name of a requirement in that spec.

  Background:
    Given a campaign owned by the owner
    And the member plays in the campaign

  Rule: Owner and admin manage a campaign

    Scenario Outline: The <actor> tries to <action> the campaign
      When the <actor> tries to <action> the campaign
      Then the request is <outcome>

      Examples:
        | actor    | action          | outcome           |
        | owner    | edit            | allowed           |
        | owner    | add a player to | allowed           |
        | owner    | delete          | allowed           |
        | member   | edit            | permission_denied |
        | member   | add a player to | permission_denied |
        | member   | delete          | permission_denied |
        | gm       | edit            | allowed           |
        | gm       | add a player to | allowed           |
        | gm       | delete          | allowed           |
        | admin    | edit            | allowed           |
        | admin    | add a player to | allowed           |
        | admin    | delete          | allowed           |
        # To someone outside the campaign it doesn't exist
        | outsider | edit            | not_found         |
        | outsider | add a player to | not_found         |
        | outsider | delete          | not_found         |

    Scenario: A member leaves
      When the member leaves the campaign
      Then the request is allowed
      And the member no longer sees the campaign

  Rule: Distance setting

    Scenario Outline: The <actor> tries to change how the campaign measures distance
      When the <actor> tries to change the distance setting of the campaign
      Then the request is <outcome>

      Examples:
        | actor    | outcome           |
        | owner    | allowed           |
        | gm       | allowed           |
        | admin    | allowed           |
        | member   | permission_denied |
        | outsider | not_found         |

  Rule: Owner cannot be removed

    Scenario: An admin removes the owner
      When the admin removes the owner from the campaign
      Then the request is failed_precondition
      And the owner still sees the campaign

  Rule: Read a character

    Scenario Outline: The <actor> reads the member's character
      Given the member has a character
      When the <actor> tries to read the character
      Then the request is <outcome>

      Examples:
        | actor    | outcome   |
        | member   | allowed   |
        | owner    | allowed   |
        | gm       | allowed   |
        | admin    | allowed   |
        | outsider | not_found |

    Scenario: Another member can't manage it
      Given the member has a character
      Then the owner can't manage the character
      And the member can manage the character

  Rule: List own characters

    Scenario Outline: The <actor> lists their own characters
      Given the member has a character
      Then the character <is listed> among the own characters of the <actor>

      Examples:
        | actor    | is listed     |
        | member   | is listed     |
        | owner    | is not listed |
        | gm       | is not listed |
        | admin    | is not listed |

    Scenario: A member who left
      Given the member has a character
      When the member leaves the campaign
      Then the character is not listed among the own characters of the member
      When the owner adds the member to the campaign again
      Then the character is listed among the own characters of the member
