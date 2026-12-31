# Spec Delta

## Purpose

Lets a GM see afterwards who did what in a campaign.

## ADDED Requirements

### Requirement: Campaign audit log
The system SHALL keep a log per campaign of who changed what and when, which GMs can read.

#### Scenario: A prop sends a message
- **WHEN** an API token sends a message while a campaign is played
- **THEN** the audit log of that campaign lists the message with the name of the token
