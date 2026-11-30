package sessions

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

// #4144: a damaged frame in a packed session file — a header that is no
// frame's, lengths that run past the file, blocks that do not decode — is
// passed, and the frames after it count as before, the tail moving past the
// damage instead of holding there while the file grows. The file is built
// the way dsh writes one, from the real session lines the dsh fixtures
// carry; the damage is what a torn or overwritten frame looks like on disk.
func TestFramesResyncPastDamaged(t *testing.T) {
	lines := resyncLines(t)
	frame := func(lines []string) []byte {
		enc, err := zstd.NewWriter(nil)
		if err != nil {
			t.Fatal(err)
		}
		defer enc.Close()
		return enc.EncodeAll([]byte(strings.Join(lines, "\n")+"\n"), nil)
	}
	f1 := frame(lines[0:4])
	f2 := frame(lines[4:6])
	f3 := frame(lines[6:8])
	p := filepath.Join(t.TempDir(), "session.v3.jsonl.zstd")

	// the damages: blocks that do not decode (the checksum flipped), a
	// start that is no frame's (the magic overwritten), lengths that run
	// past the file (the first block header made to ask for megabytes)
	damages := map[string]func([]byte) []byte{
		"blocks that do not decode": func(b []byte) []byte {
			out := slices.Clone(b)
			out[len(out)-4] ^= 0xFF
			return out
		},
		"a start that is no frame's": func(b []byte) []byte {
			out := slices.Clone(b)
			copy(out, "JUNK")
			return out
		},
		"lengths that run past the file": func(b []byte) []byte {
			out := slices.Clone(b)
			block := 5 + frameHeaderLen(out[4])
			out[block], out[block+1], out[block+2] = 0xF9, 0xFF, 0xFF // last block, ~2 MiB
			return out
		},
	}
	for name, damage := range damages {
		t.Run(name, func(t *testing.T) {
			write := func(parts ...[]byte) {
				t.Helper()
				var b []byte
				for _, x := range parts {
					b = append(b, x...)
				}
				if err := os.WriteFile(p, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			st := func(old *state) *state {
				t.Helper()
				fi, err := os.Stat(p)
				if err != nil {
					t.Fatal(err)
				}
				return parseDsh(file{agent: "dsh", path: p, main: true, size: fi.Size(), mod: modOf(fi.ModTime())}, old)
			}
			write(f1, damage(f2), f3)

			// the whole read: the head and the frames after the damage
			// count; the read goes on from the first frame past it
			s := st(nil)
			if s.ID != "dsh-a" || s.Title != "Tidy the build script" {
				t.Fatalf("the session header or title was lost: %+v", s)
			}
			if len(s.Models) != 1 || s.Models[0].v.Input != 10 {
				t.Fatalf("session totals did not include just the intact reply: %+v", s.Models)
			}
			if tail := s.more().Dsh.Tail; tail == nil || tail.Off != int64(len(f1)+len(f2)+len(f3)) {
				t.Fatalf("the tail did not reach the end of the intact frame: %+v", tail)
			}
			// The fixture's damaged frame holds a 100-input-token call.
			// Only the intact frame's 10-input-token call should count.
			calls := func(old *callFile, wantKept int, wantInput []int) *callFile {
				t.Helper()
				st, kept, ok := readDshCalls(file{agent: "dsh", path: p, size: mustSize(t, p), mod: modOf(mustMod(t, p))}, old)
				var in []int
				for _, c := range st.Calls {
					in = append(in, c.Input)
				}
				if !ok || kept != wantKept || !slices.Equal(in, wantInput) {
					t.Fatalf("got calls with input tokens %v and %d kept (ok=%v), want %v and %d kept", in, kept, ok, wantInput, wantKept)
				}
				return st
			}
			oldCalls := calls(nil, 0, []int{10})

			// The file grows: the next read keeps the old call and takes
			// the new frame alone.
			f4 := frame(lines[4:5])
			write(f1, damage(f2), f3, f4)
			s = st(s)
			if tail := s.more().Dsh.Tail; tail == nil || tail.Off != int64(len(f1)+len(f2)+len(f3)+len(f4)) {
				t.Fatalf("the appended frame was not read: %+v", tail)
			}
			calls(oldCalls, 1, []int{10, 100})
		})
	}
}

// Nothing after the damage: a file that ends in the damaged frame is still
// read as one being written, the read waiting where it stood — no resync
// into nothing, and no error out of parseDsh.
func TestFramesResyncAtTheEndWaits(t *testing.T) {
	lines := resyncLines(t)
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	f1 := enc.EncodeAll([]byte(strings.Join(lines[0:4], "\n")+"\n"), nil)
	f2 := enc.EncodeAll([]byte(strings.Join(lines[4:8], "\n")+"\n"), nil)
	p := filepath.Join(t.TempDir(), "session.v3.jsonl.zstd")
	badMagic := slices.Clone(f2)
	copy(badMagic, "JUNK")
	badChecksum := slices.Clone(f2)
	badChecksum[len(badChecksum)-1] ^= 0xFF
	for name, last := range map[string][]byte{
		"bad magic":     badMagic,
		"bad checksum":  badChecksum,
		"partial frame": f2[:len(f2)-1],
	} {
		t.Run(name, func(t *testing.T) {
			b := append(slices.Clone(f1), last...)
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
			fi, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			s := parseDsh(file{agent: "dsh", path: p, main: true, size: fi.Size(), mod: modOf(fi.ModTime())}, nil)
			if tail := s.more().Dsh.Tail; tail == nil || tail.Off != int64(len(f1)) {
				t.Fatalf("the read did not wait at the damaged or partial frame: %+v", tail)
			}
		})
	}
}

// A resume offset into the contents of a lost frame belongs only to that
// frame. The next intact frame must be read from its first byte.
func TestFramesResyncDropsSavedSkip(t *testing.T) {
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	lost := enc.EncodeAll([]byte("an earlier line\nan unfinished line"), nil)
	copy(lost, "JUNK")
	packed := append(lost, enc.EncodeAll([]byte("a new line\n"), nil)...)
	p := filepath.Join(t.TempDir(), "session.v3.jsonl.zstd")
	if err := os.WriteFile(p, packed, 0o644); err != nil {
		t.Fatal(err)
	}
	var lines []string
	_, _, _, err = scanFrames(p, 0, int64(len("an earlier line\n")), func(line []byte) bool {
		lines = append(lines, string(line))
		return true
	})
	if err != nil || !slices.Equal(lines, []string{"a new line"}) {
		t.Fatalf("resumed with lines %q and error %v", lines, err)
	}
}

// resyncLines is the real session lines the dsh fixture carries, as dsh
// wrote them.
func resyncLines(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "dsh", "sessions", "work-dsh-3f2a", "dsh-a", "session.v3.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) != 8 {
		t.Fatalf("the fixture's lines changed: %d", len(lines))
	}
	return lines
}

func mustSize(t *testing.T, p string) int64 {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Size()
}

func mustMod(t *testing.T, p string) time.Time {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.ModTime()
}
