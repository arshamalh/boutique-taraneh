package media

import (
	"encoding/binary"
	"testing"
)

func TestKind(t *testing.T) {
	cases := map[string][2]string{
		"a.JPEG": {"image", ".jpg"}, "b.mov": {"video", ".mov"}, "c.HEIC": {"image", ".heic"}, "d.mp4": {"video", ".mp4"},
	}
	for name, want := range cases {
		k, ext, err := Kind(name)
		if err != nil || k != want[0] || ext != want[1] {
			t.Errorf("Kind(%q) = %q %q %v", name, k, ext, err)
		}
	}
	if _, _, err := Kind("x.exe"); err == nil {
		t.Error("exe accepted")
	}
}

// jpegWithOrientation builds the smallest JPEG prefix carrying an EXIF
// Orientation tag.
func jpegWithOrientation(o uint16, bo binary.ByteOrder, mark string) []byte {
	tiff := make([]byte, 8+2+12+4)
	copy(tiff, mark)
	bo.PutUint16(tiff[2:], 42)
	bo.PutUint32(tiff[4:], 8)
	bo.PutUint16(tiff[8:], 1)       // one IFD entry
	bo.PutUint16(tiff[10:], 0x0112) // Orientation
	bo.PutUint16(tiff[12:], 3)      // SHORT
	bo.PutUint32(tiff[14:], 1)      // count
	bo.PutUint16(tiff[18:], o)      // value
	app1 := append([]byte("Exif\x00\x00"), tiff...)
	b := []byte{0xFF, 0xD8, 0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(b[4:], uint16(len(app1)+2))
	b = append(b, app1...)
	return append(b, 0xFF, 0xDA, 0, 2)
}

func TestJPEGOrientation(t *testing.T) {
	if got := jpegOrientation(jpegWithOrientation(6, binary.BigEndian, "MM")); got != 6 {
		t.Errorf("big-endian = %d", got)
	}
	if got := jpegOrientation(jpegWithOrientation(1, binary.LittleEndian, "II")); got != 1 {
		t.Errorf("little-endian = %d", got)
	}
	if got := jpegOrientation([]byte{0xFF, 0xD8, 0xFF, 0xDA, 0, 2}); got != 0 {
		t.Errorf("no exif = %d", got)
	}
	if got := jpegOrientation([]byte("not a jpeg")); got != 0 {
		t.Errorf("garbage = %d", got)
	}
}
