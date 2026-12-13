# Edison and Tesla MQTT migration

Replace evok2mqtt on Edison and Tesla in two independent cutovers.
Keep the wired Tesla-to-Edison button path available without MQTT.
Keep DALI dimming and DALI-only light control on the current DALI bridge.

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
- [ ] Stop and disable evok2mqtt on Edison and repeat the Home Assistant checks.

## Tesla

Start this migration after completing the Edison cutover.

- [ ] Prepare the Home Assistant automation changes for buttons that use Tesla’s legacy MQTT input topics.
      Include the kitchen pendant and living-room wall light.
- [ ] Configure Nest to publish the required Tesla button events and enable MQTT.
      Verify the events before applying the Home Assistant config.
- [ ] Switch Tesla over and verify one action per press and that wired relay buttons still work.
      Disable evok2mqtt at boot after the checks pass.

## Rollback for either host

- [ ] Keep the evok2mqtt unit and its configuration installed.
- [ ] Restore the previous Nest config and restart Nest on the affected host.
- [ ] Restore the previous Home Assistant configuration.
- [ ] Start evok2mqtt and restore its previous boot setting.
- [ ] Verify the affected Home Assistant controls and wired buttons.

## Follow-up tasks

Complete the Tesla MQTT migration before working on these items.

- [ ] Investigate why Home Assistant displays the Shady shades as open after a restart.
      Verify how it combines the retained position and movement topics.

- [ ] Model each electric strike as a Nest lock with its own unlock state machine.
      On unlock, de-energize the relay, energize it for a configured interval, then de-energize it again.
      Use the unlock cycle as the only actuator command.
      Verify that the relay returns to off after the interval and on shutdown.
- [ ] Verify the timed unlock on both doors with Home Assistant offline.
      After the checks pass, remove the Home Assistant door-close reset automations.
      Keep the Home Assistant lock controls and door-contact reporting.
