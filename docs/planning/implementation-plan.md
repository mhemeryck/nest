# Implementation Plan

Nest is a distributed controller for UniPi hardware.
Local and wired control remain independent of Home Assistant and MQTT where possible.
Shady, Tesla, and Edison run Nest in production.

✅ Complete · 🟡 In progress or review · ⬜ Planned
See the [design documents](../design/README.md) for architectural details and [deployment files](../../deployments/README.md) for the installed configurations.

## Table of Contents

| Phase                                                                                                            | Status |
| ---------------------------------------------------------------------------------------------------------------- | ------ |
| [Phase 1: Sysfs Layer](#phase-1-sysfs-layer)                                                                     | ✅     |
| [Phase 2: Minimal Local Model](#phase-2-minimal-local-model)                                                     | ✅     |
| [Phase 3: Build and Deploy Pipeline](#phase-3-build-and-deploy-pipeline)                                         | ✅     |
| [Phase 4: Runtime Boundary Refactor](#phase-4-runtime-boundary-refactor)                                         | ✅     |
| [Phase 5: Passive MQTT Observability and Discovery](#phase-5-passive-mqtt-observability-and-discovery)           | ✅     |
| [Phase 6: Home Assistant MQTT Discovery Contract](#phase-6-home-assistant-mqtt-discovery-contract)               | ✅     |
| [Phase 7: Distributed Light Control Model](#phase-7-distributed-light-control-model)                             | ✅     |
| [Phase 8: Modbus RTU Transport](#phase-8-modbus-rtu-transport)                                                   | ✅     |
| [Phase 9: Local Cover Controller](#phase-9-local-cover-controller)                                               | ✅     |
| [Phase 10: Cover MQTT Commands](#phase-10-cover-mqtt-commands)                                                   | ✅     |
| [Phase 11: Cover Refinement](#phase-11-cover-refinement)                                                         | 🟡     |
| [Phase 12: Relay Light Migration](#phase-12-relay-light-migration)                                               | ✅     |
| [Phase 13: DALI Light Migration](#phase-13-dali-light-migration)                                                 | ⬜     |
| [Phase 14: Controller-Side Button Semantics](#phase-14-controller-side-button-semantics)                         | 🟡     |
| [Phase 15: Relay and Lock Entities](#phase-15-relay-and-lock-entities)                                           | 🟡     |
| [Phase 16: Legacy Service Decommissioning and Discovery](#phase-16-legacy-service-decommissioning-and-discovery) | ⬜     |
| [Phase 17: Alarm Migration](#phase-17-alarm-migration)                                                           | ⬜     |

## Phase 1: Sysfs Layer

| Scope           | Description                                                                | Status |
| --------------- | -------------------------------------------------------------------------- | ------ |
| Hardware access | Read digital inputs and write relay outputs through UniPi sysfs.           | ✅     |
| Polling         | Configurable poll intervals per device type, with hardware error handling. | ✅     |

## Phase 2: Minimal Local Model

| Scope         | Description                                                                 | Status |
| ------------- | --------------------------------------------------------------------------- | ------ |
| Configuration | Load and validate local device mappings, lights, and button bindings.       | ✅     |
| Local control | Execute button actions against local relays without a transport dependency. | ✅     |

## Phase 3: Build and Deploy Pipeline

| Scope    | Description                                                                                                | Status |
| -------- | ---------------------------------------------------------------------------------------------------------- | ------ |
| Builds   | Build Linux controller artifacts, including ARMv6 and ARMv7, with GoReleaser.                              | ✅     |
| CI       | Run lint, vet, tests, and builds on pull requests.                                                         | ✅     |
| Releases | Publish CalVer releases with checksums and changelogs on merges to master. Support manual snapshot builds. | ✅     |

## Phase 4: Runtime Boundary Refactor

| Scope      | Description                                                                                                                 | Status |
| ---------- | --------------------------------------------------------------------------------------------------------------------------- | ------ |
| Runtime    | Compose actors and manage their lifecycle in `internal/nest`.                                                               | ✅     |
| Controller | Normalize observations and dispatch semantic events to actor commands.                                                      | ✅     |
| Boundaries | Separate configuration, domain entities, registry lookups, and hardware I/O. See [Architecture](../design/architecture.md). | ✅     |

## Phase 5: Passive MQTT Observability and Discovery

| Scope              | Description                                                                                           | Status |
| ------------------ | ----------------------------------------------------------------------------------------------------- | ------ |
| MQTT actor         | Connect to the broker and publish semantic observations and availability.                             | ✅     |
| Local verification | Use a disposable broker and Home Assistant stack to exercise MQTT behavior before hardware migration. | ✅     |

## Phase 6: Home Assistant MQTT Discovery Contract

| Scope              | Description                                                                                              | Status |
| ------------------ | -------------------------------------------------------------------------------------------------------- | ------ |
| Discovery          | Publish retained device discovery per unit with stable entity identifiers.                               | ✅     |
| Commands and state | Accept light on/off commands and publish canonical JSON state. Ignore retained commands at subscription. | ✅     |
| Reconnect          | Republish discovery and availability, with Last Will and graceful offline reporting.                     | ✅     |

## Phase 7: Distributed Light Control Model

| Scope                | Description                                                                                                                                                                             | Status |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Global configuration | Select a unit from the shared configuration and project its actors, entities, and bindings into a local model.                                                                          | ✅     |
| Entity references    | Use typed semantic identifiers and actor-local endpoint references.                                                                                                                     | ✅     |
| Remote bindings      | Publish source events and execute target-local actions over MQTT. Declare transport choice per cross-unit binding. See [Distributed Light Model](../design/distributed-light-model.md). | ✅     |
| Runtime wiring       | Simplify actor setup, channel wiring, subscription, and shutdown.                                                                                                                       | ✅     |
| Controller wiring    | Keep the event dispatch sequence explicit and preserve tested behavior.                                                                                                                 | ✅     |
| Domain model         | Keep `entity.Root` as the projected entity model.                                                                                                                                       | ✅     |
| Registry             | Build one runtime lookup catalog with typed identifiers and private indexes. Keep protocol-specific addresses with their actors.                                                        | ✅     |

## Phase 8: Modbus RTU Transport

| Scope               | Description                                                                                                             | Status |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------- | ------ |
| Master and slave    | Configure RTU serial ports, unit IDs, event-signal coils, and state-point coils. The slave owns target-local execution. | ✅     |
| Runtime integration | Route cross-unit button events through Modbus and support optional state polling.                                       | ✅     |
| Reliability         | Keep serial reads open on an idle bus, report unanswered requests, and interrupt reads at shutdown.                     | ✅     |
| Verification        | Test in-memory and virtual serial links, then verify the installed Tesla-to-Edison RS-485 link in Phase 12.             | ✅     |

## Phase 9: Local Cover Controller

| Scope              | Description                                                                                                                                                                             | Status |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Movement FSM       | Model Open, Close, and Stop with a bounded movement deadline. Same-direction requests continue movement, and opposite requests stop it.                                                 | ✅     |
| Configuration      | Use distinct direction relays with exclusive physical output ownership and a shared maximum run time.                                                                                   | ✅     |
| Hardware execution | The sysfs actor owns relay sequencing, movement deadlines, state confirmation, failure handling, and safe shutdown.                                                                     | ✅     |
| Buttons            | Local press starts movement and release stops it.                                                                                                                                       | ✅     |
| Shady rollout      | Deploy all 12 covers and 24 button bindings, and migrate the dining-room outlet. See the [Shady deployment](../../deployments/shady/README.md) and [Cover Design](../design/covers.md). | ✅     |

## Phase 10: Cover MQTT Commands

| Scope    | Description                                                                                                   | Status |
| -------- | ------------------------------------------------------------------------------------------------------------- | ------ |
| Commands | Accept Open, Close, and Stop from Home Assistant through MQTT and route them to the local cover FSM.          | ✅     |
| State    | Publish retained movement and estimated position. Clear the retained percentage when the estimate is unknown. | ✅     |

## Phase 11: Cover Refinement

| Scope                  | Description                                                                                                     | Status |
| ---------------------- | --------------------------------------------------------------------------------------------------------------- | ------ |
| Position estimation    | Implemented time-based tracking. Start with unknown position and establish an endpoint after a full-travel run. | ✅     |
| Travel time            | Measure travel in both directions and reduce the shared 30-second cutoff where appropriate.                     | ⬜     |
| Home Assistant display | Investigate why covers may appear open after a restart despite retained positions.                              | ⬜     |

## Phase 12: Relay Light Migration

| Scope         | Description                                                                                                                                  | Status |
| ------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Wired rollout | Verify the Tesla-to-Edison RTU link and migrate 39 button mappings across 36 Edison relays.                                                  | ✅     |
| Edison MQTT   | Migrate 51 lights and outlets and two door locks to Nest. Preserve the existing DALI brightness topics and Home Assistant door-close resets. | ✅     |
| Tesla MQTT    | Migrate nine additional button inputs and eight Home Assistant automations.                                                                  | ✅     |
| Retirement    | Stop and disable modbusbackup and evok2mqtt on both hosts. Verify controls with the legacy services stopped.                                 | ✅     |

See the [migration checklist](evok2mqtt-migration.md) and [production deployment](../../deployments/tesla-edison/README.md).

## Phase 13: DALI Light Migration

| Scope           | Description                                                                                                                                            | Status |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ |
| DALI-only pilot | Wire the Tesla-to-DALI controller RS-485 link. Select one commissioned DALI-only light and one Tesla button.                                           | ⬜     |
| Control         | Run Nest on the DALI controller. Use the existing local UniPi Modbus TCP service for on/off and level feedback.                                        | ⬜     |
| Dimming         | Add hold-to-dim and stop dimming on release.                                                                                                           | ⬜     |
| Integration     | Verify physical button control without MQTT and Home Assistant. Verify MQTT commands, state, availability, and discovery.                              | ⬜     |
| Mixed lights    | Evaluate relay and DALI control together after the single-control paths work. Preserve the existing wiring and addresses during the initial migration. | ⬜     |

## Phase 14: Controller-Side Button Semantics

| Scope                | Description                                                                                                                                                                       | Status |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Events               | Implemented controller-owned press and release events derived from sysfs changes.                                                                                                 | ✅     |
| Timing               | Verify debounce and define repeated button events, holds, and timer cancellation.                                                                                                 | ⬜     |
| Cover mode           | Add a global startup setting for hold-to-move or press-to-move. Default to hold-to-move. In press-to-move mode, either button stops an active movement and release has no effect. | ⬜     |
| Multi-input triggers | Add when a concrete lighting or cover use case requires them.                                                                                                                     | ⬜     |

## Phase 15: Relay and Lock Entities

| Scope        | Description                                                                                                                                                                      | Status |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Relay model  | Introduce generic relay-backed switches with MQTT control, state, discovery, and button bindings. Migrate outlets from light entities to switches.                               | 🟡     |
| Lock model   | Integrate the pulse-operated lock FSM with controller timers and relay I/O. Route unlock through a timed relay pulse and ensure the relay returns to off on expiry and shutdown. | 🟡     |
| Lock rollout | Verify both doors with the new unlock cycle while Home Assistant is offline. Remove the door-close reset automations after the tests pass.                                       | ⬜     |

## Phase 16: Legacy Service Decommissioning and Discovery

| Scope                  | Description                                                                                                                                       | Status |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Legacy cleanup         | Audit remaining evok2mqtt consumers, including Shady. Remove stale Home Assistant mappings and retired services once their dependencies are gone. | ⬜     |
| Discovery migration    | Use MQTT discovery for Shady, Edison, and Tesla where supported. Preserve necessary manual YAML for composite entities and automations.           | ⬜     |
| Home Assistant upgrade | Update Home Assistant once the remaining legacy MQTT configuration dependencies have been resolved.                                               | ⬜     |

## Phase 17: Alarm Migration

| Scope          | Description                                                                         | Status |
| -------------- | ----------------------------------------------------------------------------------- | ------ |
| Inventory      | Map the existing alarm inputs, outputs, and Home Assistant rules.                   | ⬜     |
| Local behavior | Model alarm detection, response, and an offline disarm control on the alarm device. | ⬜     |
| Integration    | Preserve the Home Assistant control panel for arming, disarming, and state display. | ⬜     |
