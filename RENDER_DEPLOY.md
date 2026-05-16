# Render deployment notes for NATProxy signaling server

This repo can be deployed to Render as a long-running Go web service.

## What this setup hosts
- Signaling API
- Discovery API
- Health endpoint

It does **not** host the UDP relay on Render free web service. The Render config disables relay intentionally:

```bash
./signaling-server -addr 0.0.0.0:$PORT -relay ""
```

That means this deployment is good for:
- signaling tests
- discovery tests
- offer/answer exchange
- basic NATProxy app integration

## Files added
- `render.yaml`

## Deploy on Render
1. Push this repo to GitHub.
2. Log in to Render.
3. Create a new Blueprint deployment or new Web Service from the repo.
4. If using the blueprint, Render will detect `render.yaml` automatically.
5. Deploy.

## Expected public endpoints
If your Render URL is:

`https://natproxy-signaling.onrender.com`

Then these should work:

- `GET /health`
- `GET /discovery/servers`
- `POST /session/test/offer`
- `GET /session/test/offer`

Examples:

```bash
curl https://natproxy-signaling.onrender.com/health
curl https://natproxy-signaling.onrender.com/discovery/servers
curl -X POST https://natproxy-signaling.onrender.com/session/test/offer \
  -H 'Content-Type: application/json' \
  -d '{"sdp":"hello"}'
curl https://natproxy-signaling.onrender.com/session/test/offer
```

## App config after deploy
Set both values to the same Render base URL when using combined mode:

```dart
static const String SIGNALING_URL = 'https://your-render-service.onrender.com';
static const String DISCOVERY_URL = 'https://your-render-service.onrender.com';
```

## Important limitations
- Render free service may sleep when idle.
- No UDP relay in this setup.
- This is fine for getting the HTTP signaling server working first.

## If you later want full relay support
Move to a VPS or container host that supports UDP exposure and long-running processes.
