# Local Development with ngrok

ngrok creates a public HTTPS tunnel to your local server so Meta can deliver WhatsApp webhook events to it.

## Prerequisites

- A free [ngrok account](https://ngrok.com) to get your auth token
- Go installed and the project dependencies fetched (`go mod download`)

## Setup

### 1. Install ngrok

```bash
snap install ngrok
```

Or download the binary from ngrok.com and place it on your `PATH`.

### 2. Authenticate (one-time)

```bash
ngrok config add-authtoken <your-token>
```

Your auth token is available in the ngrok dashboard after signing in.

### 3. Start the server

```bash
go run main.go
```

The server starts on port `8080` by default (configurable via `PORT` in `.env`).

### 4. Start ngrok

In a separate terminal:

```bash
ngrok http 8080
```

ngrok will display a public URL, e.g.:

```
https://abc123.ngrok-free.app
```

Your webhook URL is:

```
https://abc123.ngrok-free.app/webhook
```

### 5. Register the webhook in Meta's dashboard

1. Go to **Meta App Dashboard → WhatsApp → Configuration**
2. Set **Callback URL** to your ngrok URL + `/webhook`
3. Set **Verify Token** to the value of `VERIFY_TOKEN` in your `.env` (default: `am-demo`)
4. Click **Verify and Save**
5. Under **Webhook Fields**, subscribe to `messages`

Meta sends a `GET /webhook` request to verify ownership — the server handles this automatically.

## Notes

- **Free ngrok URLs change on every restart.** You'll need to update the Callback URL in Meta's dashboard each session.
- A paid ngrok plan lets you reserve a static domain to avoid this.
- Keep both terminals (server + ngrok) running while testing.
