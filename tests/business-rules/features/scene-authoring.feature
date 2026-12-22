@scenes
Feature: Scene authoring
  Who may use the scene and room editor of docs/openspec/specs/scene-authoring/spec.md, checked against a running server.
  Each rule below has the name of a requirement in that spec.

  Rule: Only the GM authors scenes

    Scenario Outline: The <actor> tries to <action>
      When the <actor> tries to <action>
      Then the request is <outcome>

      Examples:
        | actor  | action          | outcome           |
        | gm     | read the room   | allowed           |
        | admin  | read the room   | allowed           |
        | member | read the room   | permission_denied |
        | member | read a scene    | permission_denied |
        | member | save the room   | permission_denied |
        | member | save a scene    | permission_denied |
        | member | preview a scene | permission_denied |
