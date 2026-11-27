package igimport

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFixMojibake(t *testing.T) {
	// "سلام" as Instagram exports it: each UTF-8 byte as its own \u00XX rune.
	broken := string([]rune{0xd8, 0xb3, 0xd9, 0x84, 0xd8, 0xa7, 0xd9, 0x85})
	if got := fixMojibake(broken); got != "سلام" {
		t.Errorf("got %q", got)
	}
	if got := fixMojibake("سلام"); got != "سلام" {
		t.Errorf("proper text changed: %q", got)
	}
}

func TestTitleAndCategory(t *testing.T) {
	cap := "💛🖤 ست راحتی نخی 💛\n#لباس_راحتی #بوتیک"
	if got := titleFrom(cap, time.Time{}); got != "ست راحتی نخی" {
		t.Errorf("title = %q", got)
	}
	if got := guessCategory(cap); got != "sleepwear" {
		t.Errorf("category = %q", got)
	}
	if got := guessCategory("شال نخی"); got != "scarves" {
		t.Errorf("category = %q", got)
	}
}

func TestCollectFromExport(t *testing.T) {
	root := t.TempDir()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(root, "media/reels/202611"), 0o755))
	must(os.MkdirAll(filepath.Join(root, "your_instagram_activity/media"), 0o755))
	must(os.WriteFile(filepath.Join(root, "media/reels/202611/a.mp4"), []byte("x"), 0o644))
	must(os.WriteFile(filepath.Join(root, "your_instagram_activity/media/reels.json"), []byte(
		`{"ig_reels_media":[{"media":[{"uri":"media/reels/202611/a.mp4","creation_timestamp":1795800000,"title":"Ø´Ø§Ù\u0084 Ù\u0086Ø®Û\u008c"}]}]}`), 0o644))
	posts, err := collect(root)
	must(err)
	if len(posts) != 1 || len(posts[0].files) != 1 {
		t.Fatalf("posts = %+v", posts)
	}
	if posts[0].caption != "شال نخی" {
		t.Errorf("caption = %q", posts[0].caption)
	}
}
