# Shady

Production deployment of Nest for 12 covers and the dining-room outlet.
The physical cover buttons use local sysfs inputs.
Home Assistant uses the MQTT command and state topics.

| File                         | Installed path                     |
| ---------------------------- | ---------------------------------- |
| [covers.yaml](covers.yaml)   | `/etc/nest/covers.yaml`            |
| [nest.service](nest.service) | `/etc/systemd/system/nest.service` |

Install the ARMv7 binary at `/usr/local/bin/nest`.
The systemd unit requires the dedicated system user and group `nest`.
The startup command grants that group access to the UniPi I/O value files.

Validate the configuration on Shady with its profile.

```nu
ssh shady.lan '/usr/local/bin/nest --config /etc/nest/covers.yaml --validate shady'
```

Nest is running and enabled at boot.
The configuration and service file match the installation on Shady as of 18 December 2026.
