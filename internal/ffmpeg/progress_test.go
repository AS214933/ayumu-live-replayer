package ffmpeg

import "testing"

func TestProgressParserReportsAdvancingValues(t *testing.T) {
	var parser ProgressParser

	if _, ok := parser.Feed("out_time_ms=0"); ok {
		t.Fatal("zero out_time should not count as progress")
	}
	if event, ok := parser.Feed("out_time_ms=1000"); !ok || event.OutTimeMS != 1000 {
		t.Fatalf("expected progress event, got %+v %v", event, ok)
	}
	if _, ok := parser.Feed("out_time_ms=1000"); ok {
		t.Fatal("same out_time should not count as progress")
	}
	if event, ok := parser.Feed("frame=2"); !ok || event.Frame != 2 {
		t.Fatalf("expected frame event, got %+v %v", event, ok)
	}
}
