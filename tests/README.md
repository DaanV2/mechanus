# Integration Tests

- [Integration Tests](#integration-tests)
  - [Overview](#overview)
  - [Setup](#setup)
    - [Quick Start](#quick-start)
    - [Manual Setup](#manual-setup)
  - [Testing](#testing)
    - [Running Tests](#running-tests)
    - [Cleaning Up](#cleaning-up)
  - [Development Workflow](#development-workflow)
  - [CI Integration](#ci-integration)
  - [Troubleshooting](#troubleshooting)
  - [Configuration](#configuration)

## Overview

This directory contains integration tests for the application using Playwright. These tests verify that the application works correctly from an end-user perspective by automating browser interactions.

## Setup

### Quick Start

For a complete setup that prepares everything for development or testing:

```bash
# For development environment
make dev-setup

# For test environment (sets up and runs tests)
make test-setup
```

### Manual Setup

If you prefer to set up components individually:

```bash
# Install dependencies:
make setup

# Build the server Docker image (from project root):
make image

# Start the server:
make server
```

## Testing

### Running Tests

To run all tests:

```bash
# Ensure you have executed something like: make test-setup

make test
```

### Layout

| Folder                               | What it holds                                  | Playwright projects        |
| ------------------------------------ | ---------------------------------------------- | -------------------------- |
| [`business-rules`](./business-rules) | Who may do what and who sees what, as Gherkin  | `business-rules`           |
| [`browser`](./browser)               | What a user does in the web client             | One per browser and device |
| [`lib`](./lib)                       | Helpers both use                               |                            |

### Helpers

Set up what a test needs through [`lib`](./lib), instead of writing it in the spec:

| Need                                  | Use                                                                        |
| ------------------------------------- | -------------------------------------------------------------------------- |
| The admin, logged in to the API       | The `admin` fixture                                                        |
| A new user, or GM                     | `await newActor()`, `await newActor({ roles: ["gm"] })`                    |
| To call the API as one of them        | `actor.call(method, body)`, or `actor.send` when the server may refuse     |
| Campaigns, characters, journal, scene | `Campaign`, `Character`, `Journal` and `Scene` in [`lib/api`](./lib/api)     |
| To log in or sign up in the browser   | `login` and `signup`, or `submitLogin` and `submitSignup` on the open form |
| A second browser, for another user    | `await openPage()`, closed after the test                                  |
| A paired touch screen                 | `pairTouchScreen`                                                          |

An actor is also a `User`, so it can be given to `login`. The `admin` and `newActor` fixtures need no browser, the business
rules have them too. In `beforeAll`, use `Actor.admin(request)`.

### Time Limit

A test may take 30 seconds, its `beforeEach` hooks and fixtures included (`lib/timing.ts`). That is a hard cap: in a browser test,
`test.setTimeout` and `test.slow` fail the test. Split a test that doesn't fit, or set up more of it through the API.
A local run uses a worker per four cores: a browser per core overloads the machine.
CI runs 2 workers per shard: its runner renders in software, where a screenshot takes seconds, and longer with a
worker per core. Keep a test that compares screenshots to a few of them.

### Business Rules

Permission and visibility rules belong here, not in a browser test: their outcome doesn't depend on the browser or
device. They are Gherkin scenarios in `business-rules/features`, run with
[playwright-bdd](https://vitalets.github.io/playwright-bdd/). Name each `Rule:` block after the requirement in
[`docs/openspec/specs`](../docs/openspec/specs) it checks. The steps in `business-rules/steps` only call the API, so
the scenarios need a server but no browser or web client. They cover the `campaigns` requirements "Owner and admin
manage a campaign", "Distance setting", "Owner cannot be removed", "Read a character" and "List own characters", the `battle-maps` requirement "Touch lock", the
`game-primitives` requirements "Resource bars" and "Changing values", the
`live-updates` requirements "Updates say what changed, not how" and "Updates end with access", and the
`scene-authoring` requirement "Only the GM authors scenes". New or changed permission and visibility rules get their scenarios here.

### Server Configuration

The server of the tests runs with the example files of `docs/examples/battlemap`, and the files of `test-data/config`
copied over them: a room with extra screens for the touch tests.

### Errors in the Browser

A test fails when a page has an uncaught error or logs one with `console.error`. Import `test` and `expect` from
`tests/lib/fixtures` (`client/tests/fixtures` in the client), not from `@playwright/test`. A test that provokes an
error on purpose names it: `test.use({ allowedErrors: /could not refresh the session/ })`.

### Cleaning Up

To clean up Docker containers and test artifacts:

```bash
# Full cleanup (removes dependencies, browser installations, and test results)
make clean
```

## Development Workflow

**initial setup**

```bash
# From project root
make image

# From tests directory
make dev-setup
```

**start local server**:

```bash
# Use Docker container (recommended for consistency with CI)
make server

# Or use local Go server (for development with hot reloading)
make local-server
```

**write and run tests**

Create or modify tests in the `browser` or `business-rules` directory

```bash
# Run specific tests with:
npx playwright test <test-file-path>

# Run with UI mode for debugging:
npx playwright test --ui

# `npm run test` also turns the .feature files into tests. With npx, do that first, or the business rules are
# skipped (or run as they were last generated). For only the business rules, which need no browser:
npm run test:rules

# View Test Results
npx playwright show-report
```

## CI Integration

The tests are configured to run in GitHub Actions using the Playwright Docker image. The workflow:

1. Builds the application Docker image
2. Sets up the test environment
3. Runs all tests
4. Uploads test reports as artifacts

## Troubleshooting

- **Tests can't connect to server**: Ensure the server is running and accessible at http://127.0.0.1:8080
- **Browser installation issues**: Try running `npx playwright install` manually
- **Docker errors**: Make sure Docker is running and you have permission to create containers
- **Test failures**: Check the Playwright report for detailed error information

## Configuration

The Playwright configuration is in `playwright.config.ts`. Key settings:

- Tests run against http://127.0.0.1:8080 by default (or host.docker.internal in Docker)
- Tests are configured to run in Chromium, Firefox, WebKit, and mobile emulation
- Traces are captured on test retry for debugging

## Multi-Backend Database Testing

The integration tests support running against multiple database backends: **SQLite**, **InMemory**, and **PostgreSQL**. Each backend has its own Docker Compose configuration file.

### Running Tests with Different Database Backends

To run tests against a specific database backend locally:

```bash
# SQLite (file-based database)
make server DB_BACKEND=sqlite
npm run test

# InMemory (default - fastest, no persistence)
make server DB_BACKEND=inmemory
npm run test

# PostgreSQL (requires Docker to start PostgreSQL container)
make server DB_BACKEND=postgres
npm run test
```

### Database Backend Configuration Files

Each backend has a dedicated Docker Compose file in the `tests/` directory:

- `docker-compose.sqlite.yaml` - SQLite file-based database
- `docker-compose.inmemory.yaml` - In-memory SQLite database (default, fastest)
- `docker-compose.postgres.yaml` - PostgreSQL with dedicated database container

### CI/CD Matrix Testing

In CI, the Playwright tests run against the **SQLite** backend only (`.github/workflows/e2e-tests.yaml`). What differs per database is covered by the server's own integration tests in [`server/tests/integration`](../server/tests/integration), which CI runs against SQLite and PostgreSQL (see [`server/tests/README.md`](../server/tests/README.md)). The other backends can still be run locally as shown above.

---

For more information on Playwright, visit the [official documentation](https://playwright.dev/docs/intro).

