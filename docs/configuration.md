# Configuration

## Files

Socquette uses one directory: the one named by the `SOCQUETTE_CONF` environment variable when it is set, else the
current directory. It holds:

| File             | Written by                         | Content                                         |
|------------------|------------------------------------|-------------------------------------------------|
| `socquette.toml` | the configuration window (or you)  | the configuration below                         |
| `socquette.log`  | the server, service actions        | connections, authentication failures, reloads   |
| `socquette.pid`  | the window, for a background server | PID of the server started without the service |

The Windows service and the systemd unit get `SOCQUETTE_CONF` set to the directory the window was using when it
installed them, so they read the same file.

The running server checks the file every 2 seconds and applies changes on the fly: new users and rights apply to new
connections, listener changes rebind the proxy. Connections already open are not cut (except UDP relaying of a SOCKS
proxy whose address changes). An invalid file is reported in `socquette.log` and ignored: the server keeps the last
valid configuration. A missing file means both proxies are disabled, unless
[environment variables](#environment-variables) enable them.

## `socquette.toml`

```toml
[http]
enabled = true
listen = "0.0.0.0"
port = 8080
anonymous = false

[socks]
enabled = true
listen = "0.0.0.0"
port = 1080
anonymous = false
advertise_address = "my-home.example.org"

[[users]]
name = "alice"
password_hash = "$2a$10$..."
http = true
socks = true

[[networks]]
name = "lan"
addresses = ["192.168.1.0/24", "fd00::/8", "203.0.113.7"]
http = true
socks = true
```

| Key                       | Default   | Meaning                                                                             |
|---------------------------|-----------|-------------------------------------------------------------------------------------|
| `http.enabled`            | `false`   | Run the HTTP proxy.                                                                 |
| `http.listen`             | `0.0.0.0` | IP address to listen on: `0.0.0.0` (all IPv4), `::` (all), `127.0.0.1`, an interface IP. |
| `http.port`               | `8080`    | TCP port, 1–65535.                                                                  |
| `http.anonymous`          | `false`   | Also accept clients that send no credentials. Wrong credentials are still refused. |
| `socks.enabled`           | `false`   | Run the SOCKS5 proxy.                                                               |
| `socks.listen`            | `0.0.0.0` | As for HTTP.                                                                        |
| `socks.port`              | `1080`    | TCP port, and UDP port of the UDP relay (same number).                              |
| `socks.anonymous`         | `false`   | As for HTTP.                                                                        |
| `socks.advertise_address` | `""`      | IP or host name announced to UDP clients (your public address); empty: `0.0.0.0`. |
| `users[].name`            |           | User name, unique, at most 255 bytes.                                               |
| `users[].password_hash`   |           | bcrypt hash of the password (the window or `socquette --hash-password` computes it). |
| `users[].http`            | `false`   | The user may use the HTTP proxy.                                                    |
| `users[].socks`           | `false`   | The user may use the SOCKS proxy.                                                   |
| `networks[].name`         |           | Name of a trusted network, unique; shown in the log's `user` column.              |
| `networks[].addresses`    |           | At least one IP or CIDR subnet, IPv4 or IPv6 (`192.168.1.0/24`, `fd00::/8`); a bare IP is a `/32` or `/128`. |
| `networks[].http`         | `false`   | Clients from these addresses may use the HTTP proxy without credentials.           |
| `networks[].socks`        | `false`   | Clients from these addresses may use the SOCKS proxy without credentials.          |

A client that sends no credentials is accepted when its source address is in a trusted network that has the right to
use the proxy (the first such network, in file order, names it in the log), else when the proxy is anonymous. A client
that sends credentials is checked on them alone: wrong credentials are refused even from a trusted network. On a
proxy listening on `::`, IPv4 clients (seen as `::ffff:a.b.c.d`) match the IPv4 entries. The source address is the TCP
peer's: behind a reverse proxy (see the [user guide](user-guide.md#http-proxy-behind-a-tls-reverse-proxy)), it is the
reverse proxy's, and `X-Forwarded-For` is not trusted. In Docker with published ports, it may be Docker's: see
[the user guide](user-guide.md#dont-publish-the-ports--p-with-trusted-networks).

The HTTP and SOCKS proxies can't both be enabled on the same address and port. A host name in `advertise_address`
(e.g. a dynamic DNS name) is resolved at every UDP association, so a changing home IP is followed.

To compute a password hash by hand, any bcrypt tool works, e.g. `htpasswd -nbB alice password` (keep the part after
`alice:`).

## Environment variables

The server also reads these variables, which override the matching keys of `socquette.toml` (the file is then
optional: without it, they apply on top of the defaults). An unset or empty variable leaves its key as is. Booleans
take `true` or `false` (also `1`/`0`).

| Variable                            | Key                       |
|-------------------------------------|---------------------------|
| `SOCQUETTE_HTTP_ENABLED`            | `http.enabled`            |
| `SOCQUETTE_HTTP_LISTEN`             | `http.listen`             |
| `SOCQUETTE_HTTP_PORT`               | `http.port`               |
| `SOCQUETTE_HTTP_ANONYMOUS`          | `http.anonymous`          |
| `SOCQUETTE_SOCKS_ENABLED`           | `socks.enabled`           |
| `SOCQUETTE_SOCKS_LISTEN`            | `socks.listen`            |
| `SOCQUETTE_SOCKS_PORT`              | `socks.port`              |
| `SOCQUETTE_SOCKS_ANONYMOUS`         | `socks.anonymous`         |
| `SOCQUETTE_SOCKS_ADVERTISE_ADDRESS` | `socks.advertise_address` |

`SOCQUETTE_USER` and `SOCQUETTE_PASSWORD_HASH` (the `password_hash`, see above), set together, add one user allowed on
both proxies; a user of the same name in the file is replaced. Trusted networks can only be set in the file.

The variables are read by the server process: set them where it starts (the Docker container, the systemd unit...).
The configuration window only edits the file, so it doesn't show them. An invalid value is reported in `socquette.log`
like an invalid file, and the server keeps the last valid configuration.

## Configuration window preferences

The window's language and theme are not in `socquette.toml`: they are stored by the window itself (Fyne preferences,
under `%APPDATA%\fyne\io.github.matthieusarter.socquette` on Windows).
