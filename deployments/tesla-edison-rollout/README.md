# Tesla–Edison wall-button rollout

Use one shared [rollout config](rollout.yaml) for both hosts.
The config replaces the Python Modbus bridge for all 39 active button mappings across 36 Edison relays.
It keeps the existing coil addresses, including coil zero, and the three pairs of buttons that share a relay.

Home Assistant control stays on EVOK and evok2mqtt during this cutover.
Nest handles physical button presses and the relay power side of mixed DALI lights.
Keep the existing DALI bridge for dimming.
Pause Home Assistant commands for each load while you verify its wall button.

## Stage

Use the ARMv7 Nest binary from the successful wired pilot.
Copy the shared config into each SSH user's home directory under the same name.

```sh
scp deployments/tesla-edison-rollout/rollout.yaml edison.lan:rollout.yaml
scp deployments/tesla-edison-rollout/rollout.yaml tesla.lan:rollout.yaml
ssh edison.lan './nest-pilot --config rollout.yaml --validate edison'
ssh tesla.lan './nest-pilot --config rollout.yaml --validate tesla'
```

## Handoff

1. Stop `modbusbackupclient.service` on Tesla, then stop `modbusbackupserver.service` on Edison.
2. Confirm both units are inactive.
3. On Edison, run `sudo ~/nest-pilot --config ~/rollout.yaml edison`.
4. On Tesla, run `sudo ~/nest-pilot --config ~/rollout.yaml tesla`.
5. Check every mapped wall button against its expected load and verify that the release leaves its state unchanged.
6. Verify Home Assistant on/off and state reporting, and check dimming on the mixed DALI lights.

## Restore

1. Stop Nest with Ctrl+C on Tesla and then Edison.
2. Start `modbusbackupserver.service` on Edison and `modbusbackupclient.service` on Tesla.
3. Confirm both services are active and test a wall button.
