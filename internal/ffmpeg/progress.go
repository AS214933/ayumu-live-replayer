package ffmpeg

import (
	"strconv"
	"strings"
	"time"
)

type ProgressParser struct {
	lastOutTimeMS int64
	lastFrame     int64
}

type ProgressEvent struct {
	Line      string
	OutTimeMS int64
	Frame     int64
	At        time.Time
}

func (p *ProgressParser) Feed(line string) (ProgressEvent, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return ProgressEvent{}, false
	}

	key, value, ok := strings.Cut(line, "=")
	if !ok {
		return ProgressEvent{}, false
	}

	event := ProgressEvent{Line: line, At: time.Now()}
	switch key {
	case "out_time_ms":
		outTime, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || outTime <= p.lastOutTimeMS {
			return ProgressEvent{}, false
		}
		p.lastOutTimeMS = outTime
		event.OutTimeMS = outTime
		event.Frame = p.lastFrame
		return event, true
	case "frame":
		frame, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || frame <= p.lastFrame {
			return ProgressEvent{}, false
		}
		p.lastFrame = frame
		event.Frame = frame
		event.OutTimeMS = p.lastOutTimeMS
		return event, true
	default:
		return ProgressEvent{}, false
	}
}
