package tts

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPlayMP3PortablePlayers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts as player substitutes")
	}
	for _, player := range []string{"mpv", "ffplay"} {
		t.Run(player, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("MARKER", filepath.Join(dir, "played"))
			script := `#!/bin/sh
for arg do
 case "$arg" in *volume=2.5) gain=yes ;; esac
done
[ "$gain" = yes ] && [ -s "$arg" ] && echo played >> "$MARKER"
`
			if err := os.WriteFile(filepath.Join(dir, player), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			if err := PlayMP3IntervalVolume(context.Background(), []byte("audio"), 2, 0, 2.5); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(os.Getenv("MARKER")); err != nil || string(got) != "played\nplayed\n" {
				t.Fatalf("playback %q, error %v", got, err)
			}
		})
	}
}
