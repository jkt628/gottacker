# gottacker

Work-alike [gattacker] written in [Go](https://go.dev).

## Terminology

* peripheral: the real peripheral to examine, _e.g._, sensor, fitness tracker.  from Bluetooth LE.
* central: scans for and connects to peripheral services, _e.g._, app, controller.  from Bluetooth LE.
* remote: acts as a central to peripheral at behest of intercept(s).
* intercept: acts like peripheral, advertises its presence and services, bound to remote.  we want central
  to connect here to monitor communication.

## Goals

* remote
  * compatible with [gattacker] ws-slave.js
  * compatible with [tinygo](https://tinygo.org/)
* intercept
  * pipeline architecture allows
    * logging
    * recording in [pcapng](https://pcapng.com/)
    * inline modification

[gattacker]: https://github.com/securing/
