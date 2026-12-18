# Long-Term Ideas

Deferred ideas, not implementation commitments.
Strikethrough marks implemented ideas.

## Input Model

- Extend existing `pressed` / `released` events with long-press, repeat, and duration semantics
- Evaluate use cases for multiple buttons per digital input; the current model already supports this mapping
- Verify hardware debounce and define repeated button events and timer cancellation
- Multi-input triggers for concrete lighting or cover use cases
- Duration-driven dimmer control

## Cover Refinement

- Measure travel in both directions and adjust the shared 30-second cutoff
- Review cover position display and position control in Home Assistant
- Configurable global hold-to-move or press-to-move mode with either button stopping an active movement

## Automation Model

- Button bindings for relays, motors, and ~~covers~~
- Semantic-event automation handler
- ~~Explicit action-to-command model~~
- Short- and long-press light actions

## Actuator Model

- Two-relay motor actuators
- Covers built on motors
- Separate motor and cover state

## Event System

- Actuator and automation event types
- Event tracing and structured flow logging
- Extend the existing controller-centered integration topology only when new integrations require it

## Transport And Integration

- GPIO v2 ABI over UniPi sysfs
- Home Assistant discovery contract refinements
- Existing MQTT-facing options in discovery; no separate HA config layer
- Discovery behavior for disabled entities
- ~~Ownership of transport address parsing and lookup~~
- Actor package grouping as integrations grow

## Configuration Distribution

- Configuration-management API and Terraform provider
- Remote delivery of unit configuration over a control plane
- ~~The current runtime reads a shared configuration file and selects one unit~~
- ~~Keep domain lookups in the registry and transport addresses with their integrations~~

## Shady Rollout Follow-up

- Configure the dining-room outlet (`eetkamer stopcontact`, relay `ro_3_01`) as an explicit controllable relay
- ~~Preserve MQTT on/off control without a physical button binding~~

## Operations

- ~~Dedicated `validate` command~~ (available as the `--validate` flag)
- Example configs: input-only, relay-only, ~~local cover~~
- ~~Startup validation against live sysfs state~~
- Reproducible NixOS UniPi images
- Simple server-driven local web UI, likely `htmx`
