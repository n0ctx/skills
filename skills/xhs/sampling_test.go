package main

import (
	"context"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestShortVideo(t *testing.T) {
	if os.Getenv("XHS_TEST_BROWSER") != "1" {
		t.Skip("requires FFmpeg")
	}
	dir := t.TempDir()
	video := filepath.Join(dir, "short.mp4")
	if out, e := exec.Command("ffmpeg", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=red:size=64x64:rate=2:duration=0.5", "-f", "lavfi", "-i", "color=blue:size=64x64:rate=2:duration=0.5", "-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0", "-c:v", "mpeg4", video).CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	files, e := derive(context.Background(), video, dir, options{frames: 4})
	if e != nil || len(files) != 4 {
		t.Fatalf("two frames visible for 500 ms each, want 4 samples: %v %v", files, e)
	}
	for i, file := range files {
		f, err := os.Open(file.Path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		r, _, b, _ := img.At(0, 0).RGBA()
		if i < 2 && r <= b || i >= 2 && b <= r {
			t.Errorf("sample %d: want red, red, blue, blue; red=%d blue=%d", i, r, b)
		}
	}
}
