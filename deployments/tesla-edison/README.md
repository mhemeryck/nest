# Tesla and Edison

Production deployment of Nest on two ARMv7 UniPi controllers.

- Tesla reads 48 buttons and sends wired relay commands over Modbus or events over MQTT.
- Edison controls 53 relays, including 51 lights and outlets and two electric strikes.
- The wired link uses Modbus RTU on `/dev/ttyNS0` at 19200 baud, 8N1.
- Home Assistant handles the remaining button automations and mixed-light DALI brightness.
- Edison handles timed door release and automatic relay shutoff.

## Files

| File                             | Purpose                         |
| -------------------------------- | ------------------------------- |
| [config.yaml](config.yaml)       | Shared controller configuration |
| [edison.service](edison.service) | Edison systemd unit             |
| [tesla.service](tesla.service)   | Tesla systemd unit              |

The Home Assistant targets in the shared config declare remote MQTT bindings.
Home Assistant executes their actions.

## Installation

The initial lighting rollout uses [Nest v2026.12.13-142701](https://github.com/mhemeryck/nest/releases/tag/v2026.12.13-142701).
The Edison lock rollout uses [Nest v2026.12.22-143725](https://github.com/mhemeryck/nest/releases/tag/v2026.12.22-143725).
Download the ARMv7 archive and published checksums, verify the archive, and extract the binary.

Copy the binary, shared configuration, and the respective service file to each host.
Install the files as root with the following paths and permissions.

| File              | Installed path                     | Mode   |
| ----------------- | ---------------------------------- | ------ |
| `nest`            | `/usr/local/bin/nest`              | `0755` |
| `config.yaml`     | `/etc/nest/config.yaml`            | `0644` |
| Host service file | `/etc/systemd/system/nest.service` | `0644` |

Before replacing an installed config, preserve a backup.
Validate the config on each host with its own profile.

```nu
ssh edison.lan '/usr/local/bin/nest --config /etc/nest/config.yaml --validate edison'
ssh tesla.lan '/usr/local/bin/nest --config /etc/nest/config.yaml --validate tesla'
```

The service runs as root for access to the UniPi device files and serial port.
Its startup check requires the local modbusbackup service to be inactive.
Disable the legacy Modbus and MQTT bridges and enable Nest at boot.
Start Edison first, then Tesla.

```nu
ssh edison.lan 'sudo systemctl daemon-reload && sudo systemctl enable --now nest.service'
ssh tesla.lan 'sudo systemctl daemon-reload && sudo systemctl enable --now nest.service'
```

## Home Assistant

Use the Homelab MQTT configuration from the corresponding migration.
It contains the manual light entities, door release buttons, and the Tesla MQTT button automations.

- [Edison changes](https://github.com/mhemeryck/homelab/commit/cfbc2f6)
- [Tesla changes](https://github.com/mhemeryck/homelab/commit/123d6da)

## Rollout

See the [migration checklist](../../docs/planning/evok2mqtt-migration.md) for verified behavior, rollback, and follow-up tasks.
The earlier Modbus pilot and intermediate deployment configs are available in Git history.

## Lock rollout

- [x] Apply the additive Homelab configuration with both existing locks and new release buttons.
- [x] Verify the existing door controls.
- [x] Back up the Edison binary and config. Install the release with lock support and validate the new config.
- [x] Restart Edison and verify MQTT and Modbus startup.
- [x] Verify each release button and door contact. Verify automatic relay shutoff after the configured two-second pulse.
- [x] Remove the legacy Home Assistant locks and door-close reset automations after both doors pass.

Both installed strikes use a verified two-second pulse.
Each strike has one relay owner.
The existing lock commands work with the previous Edison configuration.
The new buttons work with the lock configuration.
To roll back, restore the previous Edison binary and config, then restart Nest.
Restore the Homelab configuration with the legacy lock entities, reset automations, and lock file mount, then restart Home Assistant.
