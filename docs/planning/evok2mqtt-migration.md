# Edison and Tesla MQTT migration

Replace evok2mqtt on Edison and Tesla in two independent cutovers.
Keep the wired Tesla-to-Edison button path available without MQTT.
Keep DALI dimming and DALI-only light control on the current DALI bridge.

## Completed

- [x] Move the wired Modbus button path to Nest on Tesla and Edison.
- [x] Enable Nest and disable the Python Modbus bridge on both hosts.
- [x] Prepare the local Homelab topic changes for the 36 Edison relays in the Nest rollout.

## Edison relay control

- [ ] Inventory Home Assistant entities and automations that depend on Edison’s legacy relay topics.
- [ ] Map the remaining relays and check the sysfs paths on Edison.
- [ ] Prepare an Edison Nest config with MQTT and distinct client identity.
- [ ] Complete the Homelab mappings for commands, state, and availability.
- [ ] Preserve the DALI brightness topics for mixed lights.
- [ ] Back up the installed Nest config and the deployed Home Assistant config.
- [ ] Review the config and agree on the live cutover window.
- [ ] Install and validate the Nest config, then restart Nest on Edison.
- [ ] Verify that Nest publishes availability and relay state.
- [ ] Stop evok2mqtt on Edison and apply the Home Assistant topic changes.
- [ ] Verify Home Assistant on/off, wall-button state updates, and dimming on a mixed DALI light.
- [ ] Disable Edison’s evok2mqtt service at boot after the checks pass.

## Tesla button events

- [ ] Inventory enabled Home Assistant automations that use Tesla’s legacy input topics.
- [ ] Include the kitchen pendant and living-room wall light in the inventory.
- [ ] Prepare a Tesla Nest config with MQTT and the required input mappings.
- [ ] Prepare Home Assistant automation changes for Nest press events.
- [ ] Back up the installed Nest config and the deployed Home Assistant config.
- [ ] Review the config and agree on the live cutover window.
- [ ] Install and validate the Nest config, then restart Nest on Tesla.
- [ ] Verify that Nest publishes the required button events.
- [ ] Stop evok2mqtt on Tesla and apply the Home Assistant automation changes.
- [ ] Verify one action per press, and check that release leaves the light state unchanged.
- [ ] Verify a wired relay button still works.
- [ ] Disable Tesla’s evok2mqtt service at boot after the checks pass.

## Rollback for either host

- [ ] Keep the evok2mqtt unit and its configuration installed.
- [ ] Restore the previous Nest config and restart Nest on the affected host.
- [ ] Restore the previous Home Assistant configuration.
- [ ] Start evok2mqtt and restore its previous boot setting.
- [ ] Verify the affected Home Assistant controls and wired buttons.
