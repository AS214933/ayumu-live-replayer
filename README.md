# Ayumu Live Replayer

Go supervisor for one RTMP ingest stream, multiple RTMP outputs, and FFmpeg-based fallback playback.

## Requirements

- Go 1.22+
- FFmpeg and FFprobe available in `PATH`
- RTMP output endpoints that accept FLV/H.264/AAC

## Configuration

Copy `config.example.yaml` to `config.yaml` and edit:

```yaml
ingest:
  listen: rtmp://0.0.0.0:1935/live
  auth:
    enabled: true
    stream_key: "change-me-stream-key"

outputs:
  - url: rtmp://example.com/live
    auth:
      enabled: true
      stream_key: "key1?txSecret=example&txTime=example"
  - url: rtmp://example.net/live
    auth:
      enabled: true
      username: output-user
      password: output-password
      stream_key: "key2"

fallback:
  mode: image_audio
  image_audio:
    image: ./media/standby.png
    audio_dir: ./media/audio
```

Fallback mode is selected at startup:

- `image_audio`: loop one image as video and loop all supported audio files in `audio_dir`
- `video_dir`: loop all supported video files in `video_dir`

Audio files are sorted by file name. Video files are sorted by file name. Generated concat playlists are written to a temporary directory.

## RTMP Ingest Auth

Input authentication is stream-key based. When `ingest.auth.enabled` is `true`, the program listens on:

```text
<ingest.listen>/<ingest.auth.stream_key>
```

For the example above, the publisher must push to:

```text
rtmp://server-address:1935/live/change-me-stream-key
```

The stream key is treated as a raw string and appended without URL escaping, so provider keys like `stream?txSecret=...&txTime=...` work as-is. Quote stream keys in YAML when they contain characters such as `?`, `&`, or `:`. The key is redacted from process startup logs and FFmpeg stderr logs.

## RTMP Output Auth

Output targets can be configured as plain URL strings or structured objects. Plain strings are still supported:

```yaml
outputs:
  - rtmp://example.com/live/key
```

For authenticated outputs, use `url` plus `auth`:

```yaml
outputs:
  - url: rtmp://example.com/live
    auth:
      enabled: true
      stream_key: "key?txSecret=example&txTime=example"
      username: user
      password: password
```

The effective push URL becomes:

```text
rtmp://user:password@example.com/live/key
```

If your provider only uses a stream key, omit `username` and `password`. The stream key is treated as a raw string and appended without URL escaping. Output stream keys and credentials are redacted from process startup logs and FFmpeg stderr logs.

## Run

```powershell
go run ./cmd/ayumu-live-replayer -config config.yaml
```

Validate config and dependencies without starting streams:

```powershell
go run ./cmd/ayumu-live-replayer -config config.yaml -check
```

Push a test live stream into the built-in listener:

```powershell
ffmpeg -re -stream_loop -1 -i sample.mp4 -c copy -f flv rtmp://127.0.0.1:1935/live/change-me-stream-key
```

Watch an output endpoint with FFplay if your RTMP server allows playback:

```powershell
ffplay rtmp://127.0.0.1:1936/live/output-stream-key-1
```

## Behavior

- The program starts fallback first.
- A live FFmpeg listener waits on `ingest.listen`, or `ingest.listen` plus `ingest.auth.stream_key` when ingest auth is enabled.
- When FFmpeg progress advances for the live listener, fallback is stopped and live output remains active.
- If live FFmpeg exits or makes no progress for `timeouts.no_progress`, fallback restarts and the listener is created again.
- Live/fallback source FFmpeg processes encode once to local UDP MPEG-TS streams.
- Each RTMP output has its own FFmpeg worker process that reads one local UDP stream and pushes to that target.
- A failed output worker restarts independently, so one bad RTMP target should not stop the source process or the other outputs.

Switching is restart-based and may have a short reconnect gap. It is not frame-perfect seamless switching.

## Tests

```powershell
go test ./...
```
