# Tesla–Edison Modbus pilot

Use one Tesla button to toggle the Kelder inkom opbouw light on Edison.
The pilot uses Tesla input `di_2_04`, Modbus unit 1 and coil 1, and Edison relay `ro_2_02`.
Both serial ports use `/dev/ttyNS0` at 19200 baud, 8 data bits, no parity, and one stop bit.

## Stage

Verify the ARMv7 release archive against its published checksum.
Copy the extracted executable and [pilot.yaml](pilot.yaml) to each host's home directory as `nest-pilot` and `pilot.yaml`.
Validate the configuration on each host while the Python bridge is running.

```sh
ssh edison.lan './nest-pilot --config pilot.yaml --validate edison'
ssh tesla.lan './nest-pilot --config pilot.yaml --validate tesla'
```

## Handoff and test

Open a terminal on each host.
Leave EVOK and evok2mqtt running and keep Home Assistant commands for this light idle.
Wall buttons that use the Python bridge are unavailable during the handoff.

1. On Tesla, run `sudo systemctl stop modbusbackupclient.service`.
2. On Edison, run `sudo systemctl stop modbusbackupserver.service`.
3. Check that both units are inactive with `systemctl is-active` on their respective hosts.
4. On Edison, run `sudo ./nest-pilot --config pilot.yaml edison`.
5. On Tesla, run `sudo ./nest-pilot --config pilot.yaml tesla`.
6. Press and release the Kelder inkom opbouw button twice.
   Check that the light toggles once on each press and holds its state on release.

## Restore

1. Stop Nest with Ctrl+C on Tesla and then Edison.
2. On Edison, run `sudo systemctl start modbusbackupserver.service`.
3. On Tesla, run `sudo systemctl start modbusbackupclient.service`.
4. Check that both services are active and the wall button works.
