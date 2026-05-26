# subsonic-mpv-api

An HTTP API for controlling mpv media player playback, integrated with Subsonic-compatible music servers.

## Prerequisites

- Go
- mpv media player installed and accessible
- A Subsonic-compatible music server

## API Endpoints

### Play Song

**POST** /api/play

Play a specific song by ID.

**Request Body:**

```
{
  "song_id": string
}
```

### Pause Playback

**POST** /api/pause

Pause current playback.

### Resume Playback

**POST** /api/resume

Resume current playback.

### Stop Playback

**POST** /api/stop

Stop playback completely.

### Set Property

**POST** /api/set

Set arbitrary mpv properties for advanced control.

**Request Body:**

```
{
  "property": string,
  "value": any
}
```

**Examples:**
```
{ "property": "volume", "value": 75 }
{ "property": "pause", "value": true }
```

### Get Status

**GET** /api/status

Retrieve current playback status.

**Response:**
```
{
  "playing": bool,
  "song_id": string,
  "position": float,
  "duration": float,
  "volume": int
}
```

**Example:**
```
{
  "playing": true,
  "song_id": "string",
  "position": 123.45,
  "duration": 245.0,
  "volume": 75
}
```
