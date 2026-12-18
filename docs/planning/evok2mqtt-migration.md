# Edison and Tesla MQTT migration

Replace evok2mqtt on Edison and Tesla in two independent cutovers.
Keep the wired Tesla-to-Edison button path available without MQTT.
Keep DALI dimming and DALI-only light control on the current DALI bridge.

## Rollout result

Completed on 13 December 2026.
Nest runs on both hosts and starts at boot.
The wired Modbus bridge and evok2mqtt are stopped and disabled on Edison and Tesla.

The [production deployment](../../deployments/tesla-edison/README.md) contains the shared config and installed systemd units.

## Edison

- [x] Inventory the Home Assistant Edison relay topics, including both door locks and their door-close reset automations.
- [x] Prepare the Home Assistant config for Edison.
  - [x] Map all 51 existing Edison light entries to Nest and keep their DALI brightness settings.
  - [x] Map the front and basement door lock commands and door-close resets.
        Preserve the existing command polarity and door-contact state templates.
- [x] Configure Nest for all Edison relay dependencies and enable MQTT.
      Retain the existing Home Assistant lock controls.
      Verify availability and state before applying the Home Assistant config.
- [x] Apply the Edison-only Home Assistant config and verify light commands and both door unlock and reset cycles.
- [x] Stop and disable evok2mqtt on Edison and verify Nest stays active.
- [x] Repeat the Home Assistant light and door checks with evok2mqtt stopped.

## Tesla

- [x] Prepare the Home Assistant automation changes for buttons that use Tesla’s legacy MQTT input topics.
      Include the kitchen pendant and living-room wall light.
- [x] Add the nine automation inputs to the local Tesla Nest config.
- [x] Add remote MQTT bindings for the nine Home Assistant inputs.
      Home Assistant runs the target actions.
- [x] Install the bindings on Tesla and verify Nest starts with 48 inputs, Modbus, and MQTT.
- [x] Verify that the new kitchen pendant input publishes press and release events.
- [x] Apply the Tesla Home Assistant config and verify that the migrated buttons work.
- [x] Stop and disable evok2mqtt on Tesla and verify Nest stays active.
- [x] Recheck a migrated DALI button and a wired Modbus button with evok2mqtt stopped.

## Rollback for either host

Use these steps if the MQTT cutover needs to be restored to the previous configuration.

- Keep the evok2mqtt unit and its configuration installed.
- Restore the previous Nest config and restart Nest on the affected host.
- Restore the previous Home Assistant configuration.
- Start evok2mqtt and restore its previous boot setting.
- Verify the affected Home Assistant controls and wired buttons.

## Follow-up tasks

- [ ] Audit remaining evok2mqtt dependencies, starting with Shady.
      Check which Home Assistant entities, automations, and other MQTT consumers still use legacy topics.
      Remove stale mappings and decommission each bridge once its remaining dependencies are migrated or retired.

- [ ] Investigate why Home Assistant displays the Shady shades as open after a restart.
      Verify how it combines the retained position and movement topics.

- [ ] Add a generic relay entity for on/off loads such as power outlets.
      Let lights and locks use relay outputs while keeping their own behavior and Home Assistant entity types.
- [ ] Model each electric strike as a Nest lock with its own unlock state machine.
      On unlock, de-energize the relay, energize it for a configured interval, then de-energize it again.
      Use the unlock cycle as the only actuator command.
      Verify that the relay returns to off after the interval and on shutdown.
- [ ] Verify the timed unlock on both doors with Home Assistant offline.
      After the checks pass, remove the Home Assistant door-close reset automations.
      Keep the Home Assistant lock controls and door-contact reporting.
