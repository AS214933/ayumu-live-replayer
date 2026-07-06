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
  listen: rtmp://0.0.0.0:1935/live/input

outputs:
  - rtmp://example.com/live/key1
  - rtmp://example.net/live/key2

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
ffmpeg -re -stream_loop -1 -i sample.mp4 -c copy -f flv rtmp://127.0.0.1:1935/live/input
```

Watch an output endpoint with FFplay if your RTMP server allows playback:

```powershell
ffplay rtmp://127.0.0.1:1936/live/out1
```

## Behavior

- The program starts fallback first.
- A live FFmpeg listener waits on `ingest.listen`.
- When FFmpeg progress advances for the live listener, fallback is stopped and live output remains active.
- If live FFmpeg exits or makes no progress for `timeouts.no_progress`, fallback restarts and the listener is created again.
- Outputs use FFmpeg `tee` with FIFO recovery. A failed output should retry independently while other outputs continue.

Switching is restart-based and may have a short reconnect gap. It is not frame-perfect seamless switching.

## Tests

```powershell
go test ./...
```
