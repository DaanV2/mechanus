@integrations
Feature: Integrations
  Who may set up integrations, from docs/openspec/changes/add-secrets-web-entry, checked against a running server.

  Rule: Integrations are set up in the web app

    Scenario Outline: The <actor> tries to <action>
      When the <actor> tries to <action>
      Then the request is <outcome>

      Examples:
        | actor  | action                  | outcome           |
        | admin  | read the integrations   | allowed           |
        | gm     | read the integrations   | permission_denied |
        | member | read the integrations   | permission_denied |
        | gm     | save the hue bridge     | permission_denied |
        | gm     | save the mqtt broker    | permission_denied |
        | gm     | remove an integration   | permission_denied |
        | gm     | search for hue bridges  | permission_denied |
        | gm     | pair a hue bridge       | permission_denied |

    Scenario: No answer holds a secret
      When the admin saves a broker password
      Then no answer about the integrations holds it
