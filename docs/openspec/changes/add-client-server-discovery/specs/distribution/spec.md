# Spec Delta

## MODIFIED Requirements

### Requirement: LAN announcement
The server SHALL announce itself on the local network over mDNS and SHALL answer for its host name under `.local`, `mechanus.local` by default. It SHALL still start when it can't listen for mDNS.

#### Scenario: Server starts
- **WHEN** the server starts on a LAN
- **THEN** an mDNS browser on the same network sees the Mechanus service

#### Scenario: Open by name
- **WHEN** a device on the same network that resolves `.local` names opens `http://mechanus.local:<port>`
- **THEN** the client loads without an IP address being typed

## ADDED Requirements

### Requirement: Connect a device
The client SHALL show admins the addresses other devices can open the app on, the `.local` name first and an IP address besides it, each available as a QR code. It SHALL NOT offer a loopback address.

#### Scenario: On the server machine
- **WHEN** an admin opens the devices page on `localhost`
- **THEN** it lists the `.local` name and the LAN address of the server, with a QR code of the chosen one

#### Scenario: Opened by name
- **WHEN** an admin opens the devices page on the `.local` name
- **THEN** it lists the name and the LAN address of the server
