# Locks Controller

## Overview

A lock controls a door strike through a dedicated relay.
An unlock request energizes the relay for a configured duration.
The door latches mechanically.
The relay state cannot confirm that the door is closed or secure.

## Release FSM

```mermaid
stateDiagram-v2
    [*] --> Ready
    Ready --> Releasing: Unlock / RelayOn (set deadline)
    Ready --> Ready: CheckDeadline / no effect
    Releasing --> Releasing: Unlock or CheckDeadline before deadline / no effect
    Releasing --> Ready: Deadline reached / RelayOff (clear deadline)
```

- Ready has no active deadline
- Releasing has an active deadline
- Repeated unlock requests preserve the original deadline
- Expiry takes priority over an unlock request at or after the deadline
- The pulse duration must be positive

The [lock FSM](../../internal/controller/lock/lock.go) accepts an input, the current time, and the pulse duration.
It returns the next state and a relay effect without performing I/O.

## Planned Runtime Integration

```mermaid
flowchart TD
    HA[Home Assistant] --> MQTT[MQTT actor]
    MQTT --> N[Event normalization]
    N --> D[Controller dispatcher]
    D -->|Lock request| S[SysFS actor]
    S --> F[Lock FSM]
    T[Deadline timer] --> S
    F -->|Relay effect| S
    S --> R[Door strike relay]
```

The controller routes lock requests to the sysfs actor.
The proposed runtime follows the [cover execution model](covers.md#runtime-ownership).
The sysfs actor owns the lock state, deadline timer, and relay execution.
Initialize the relay to off before accepting unlock requests.
Apply the RelayOff effect successfully before accepting another unlock request.
Attempt to de-energize the relay during shutdown and report output failures.

MQTT exposes the unlock request and release state.
Nest completes the release cycle locally without a Home Assistant reset automation.
Configuration, runtime execution, and MQTT integration remain to be implemented.
