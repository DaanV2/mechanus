# docs-site Specification

## Purpose

Publishes the documentation as a website, organised by audience, so someone can install, configure and understand Mechanus without reading the repo.

## Requirements

### Requirement: Published documentation site
The project SHALL publish its documentation as a static site on GitHub Pages, built from the Markdown in `docs/`, on every push to `main`.

#### Scenario: Merge to main
- **WHEN** a change that touches the docs or the site is merged to `main`
- **THEN** the site is rebuilt and deployed to GitHub Pages

#### Scenario: Pull request
- **WHEN** a pull request touches the docs or the site
- **THEN** CI builds the site without deploying it and fails on broken internal links

### Requirement: Docs organised by audience
The site SHALL group pages into Get started, Guides, Tools, Reference, Concepts and Developer, with navigation and search across all of them, and SHALL nest a page below another one in the sidebar where it belongs to it (Docker and running the app directly below Install).

#### Scenario: Find an install page
- **WHEN** a visitor opens the site
- **THEN** the install instructions are reachable from the top-level navigation without knowing the repo layout

#### Scenario: Search
- **WHEN** a visitor searches for a setting name
- **THEN** pages that mention it are listed

### Requirement: Existing links keep working
Moved or renamed pages SHALL keep their previous URLs through redirects.

#### Scenario: Old path
- **WHEN** a visitor opens a pre-reorganisation docs URL
- **THEN** they land on the page's new location

### Requirement: Planning material not published
The site SHALL NOT publish `docs/openspec/`.

#### Scenario: Build output
- **WHEN** the site is built
- **THEN** no OpenSpec specs or changes appear in it

### Requirement: Diagrams drawn from Markdown
The site SHALL draw ` ```mermaid ` blocks of the Markdown as diagrams, in the colours of the light or dark theme that is active.

#### Scenario: Page with a diagram
- **WHEN** a visitor opens a page with a Mermaid block
- **THEN** they see the diagram instead of its source

#### Scenario: Theme switch
- **WHEN** a visitor switches between the light and dark theme
- **THEN** the diagrams are redrawn in the colours of that theme
