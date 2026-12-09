# atolla-stats

_listenbrainz compatible self hosted scrobble collector to power [atolla](https://github.com/tx3stn/atolla) data_

## Contents

* [Why?](#why)
* [Running it](#running-it)
* [Reverse proxy](#reverse-proxy)
* [Devices and tokens](#devices-and-tokens)
* [Backups](#backups)

## Why?

Other listenbrainz compatible scrobble services use only the muicbrainz ids to identify tracks,
which is fine for recording the data, but means there are then gaps if you want to use
that data to power in app functionality.

Some up coming [atolla](https://github.com/tx3stn/atolla) functionality wants to use this data
to power some playback stats screens, so `atolla-stats` was born.

It's ingestion follows the listenbrainz API spec so it can record all the data you'd
expect with a listenbrainz scrobble service and even more (without breaking the API contract).

## Running it

1. Create the directory for the DB (mounted in the docker image as the `/data` directory)

   ```sh
   mkdir data && sudo chown 65532:65532 data
   ```

2. Generate the admin token:

   ```sh
   echo "ATOLLA_STATS_ADMIN_TOKEN=$(openssl rand -hex 32)" > .env
   ```

3. Add the config to your `compose.yaml`:

   ```yaml
   services:
     atolla-stats:
       image: ghcr.io/tx3stn/atolla-stats:latest
       restart: unless-stopped
       ports:
         - "9199:9199"
       environment:
         ATOLLA_STATS_ADMIN_TOKEN: ${ATOLLA_STATS_ADMIN_TOKEN}
       volumes:
         - ./data:/data
   ```

4. Start it:

   ```sh
   docker compose up -d
   ```

5. Check it's running:

   ```sh
   curl http://localhost:9199/healthz
   ```

### Settings

| Variable | Default | Notes |
| --- | --- | --- |
| `ATOLLA_STATS_ADMIN_TOKEN` | | Required. At least 32 characters. |
| `ATOLLA_STATS_DB_PATH` | `/data/atolla-stats.db` | |
| `ATOLLA_STATS_PORT` | `9199` | |
| `ATOLLA_STATS_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |

## Reverse proxy

Put it behind a reverse proxy that serves TLS, because tokens travel in a request header.

## Devices and tokens

Each device sends listens with its own token. You can issue and revoke them with the admin token.

Issue a token. This creates the user if it doesn't exist yet. Copy `token` from the response, because it's only shown once:

```sh
curl -X POST http://localhost:9199/tokens \
  -H "Authorization: Token $ATOLLA_STATS_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username": "test-user", "deviceName": "Pixel 8"}'
```

List tokens, with when each was last used:

```sh
curl http://localhost:9199/tokens \
  -H "Authorization: Token $ATOLLA_STATS_ADMIN_TOKEN"
```

Revoke a token with its `tokenId` from the list. The device's listens are kept:

```sh
curl -X DELETE http://localhost:9199/tokens/1 \
  -H "Authorization: Token $ATOLLA_STATS_ADMIN_TOKEN"
```

## Backups

Stop the service, copy the database, then start it again:

```sh
docker compose stop atolla-stats
cp data/atolla-stats.db atolla-stats-$(date +%F).db
docker compose start atolla-stats
```

To restore, stop the service, `sudo cp` the backup over `data/atolla-stats.db`, then start it.
