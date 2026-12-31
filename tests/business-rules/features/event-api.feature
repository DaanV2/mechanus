Feature: Event API
  Some of the rules of docs/openspec/specs/event-api/spec.md, checked against a running server. Each rule below has the
  name of a requirement in that spec.

  Rule: API tokens

    Scenario Outline: The <actor> tries to create an API token
      When the <actor> tries to create an API token
      Then the request is <outcome>

      Examples:
        | actor    | outcome           |
        | admin    | allowed           |
        | gm       | permission_denied |
        | member   | permission_denied |

    Scenario: An API token is not a user
      Given an API token of the admin
      When the API token tries to list the API tokens
      Then the request is unauthenticated

    Scenario: The gm tries to revoke an API token
      Given an API token of the admin
      When the gm tries to revoke the API token
      Then the request is permission_denied

    Scenario Outline: A token that expires <when>
      When the admin tries to create an API token that expires <when>
      Then the request is invalid_argument

      Examples:
        | when           |
        | in the past    |
        | after 3 years  |

  Rule: Messages to the GM

    Scenario Outline: The <actor> tries to read the messages
      When the <actor> tries to read the messages
      Then the request is <outcome>

      Examples:
        | actor  | outcome           |
        | gm     | allowed           |
        | member | permission_denied |
