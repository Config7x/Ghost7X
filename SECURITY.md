# Security policy

## Reporting a vulnerability

**Do not open a public issue for a security problem.**

Report it privately through GitHub: open the repository's **Security** tab →
**Report a vulnerability** (private vulnerability reporting). That opens a
private advisory visible only to the maintainers.

Please include:

- what you found, and what an attacker gets from it;
- how to reproduce it — a config, a packet capture, a patch, whatever you have;
- which version (`ghostctl version`), and which transport or carrier, if it is
  tunnel-related.

We will confirm receipt, fix it with a regression test, and ship a release.
The release notes say what was wrong and what it let somebody do; they do not
include a working exploit. You are credited by whatever name you choose, or
not at all if you prefer.

There is no bounty. This is a project maintained by one person.

## Supported versions

The current release only (`0.3.x` at the time of writing). There are no
long-term support branches: the updater verifies a signature and a checksum
and rolls itself back if the tunnels do not come back up. Staying current is
the supported configuration.

## What is in scope

- The tunnel transports: handshakes, AEAD record encryption, replay windows,
  nonce handling, FEC and the raw carriers (`paqet`, `xdi`, `ip-spoof`).
- The web panel, its authentication, its API tokens and its audit record.
- The updater and the release signing.
- The Telegram bot and its permission model.
- The installer.

## What is out of scope

- **Traffic analysis that identifies Ghost7X as Ghost7X.** The camouflage
  carriers (stealth, Chameleon) raise the cost of classification; none of them
  claims to be indistinguishable from the traffic it imitates, and an
  adversary with a full view of both ends of a flow can correlate it. This is
  a property of the problem, not a bug.
- **Denial of service by flooding a public port.** A tunnel binds a port and
  anything can send to it. The handshake is cheap to refuse and the replay
  window is bounded, which is as far as this goes.
- **Anything requiring root on a machine already running Ghost7X.** The agent
  runs as root by design — it writes systemd units and opens raw sockets.
