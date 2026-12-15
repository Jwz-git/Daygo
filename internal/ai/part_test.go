package ai

import (
	"errors"
	"testing"
)

func TestAdoptPartsShareCallerBytesAndCopyingPartsDoNot(t *testing.T) {
	image := []byte{1, 2, 3}
	adopted, err := AdoptImagePart(MediaJPEG, image)
	if err != nil {
		t.Fatal(err)
	}
	copied, err := ImagePart(MediaJPEG, image)
	if err != nil {
		t.Fatal(err)
	}
	if &adopted.data[0] != &image[0] {
		t.Fatal("AdoptImagePart copied the caller's bytes")
	}
	if &copied.data[0] == &image[0] {
		t.Fatal("ImagePart aliases the caller's bytes")
	}

	video := []byte{4, 5, 6}
	adoptedVideo, err := AdoptVideoPart(video)
	if err != nil {
		t.Fatal(err)
	}
	copiedVideo, err := VideoPart(video)
	if err != nil {
		t.Fatal(err)
	}
	if &adoptedVideo.data[0] != &video[0] || &copiedVideo.data[0] == &video[0] {
		t.Fatal("video part ownership differs from its constructor contract")
	}
	if adoptedVideo.Kind() != PartVideo || adoptedVideo.MediaType() != MediaMP4 ||
		adopted.Kind() != PartImage || adopted.MediaType() != MediaJPEG {
		t.Fatal("adopted parts have the wrong kind or media type")
	}
}

func TestAdoptPartsValidateLikeCopyingParts(t *testing.T) {
	for name, tc := range map[string]struct {
		media MediaType
		size  int
	}{
		"empty":       {MediaJPEG, 0},
		"too large":   {MediaPNG, MaxImageBytes + 1},
		"unsupported": {MediaMP4, 1},
	} {
		data := make([]byte, tc.size)
		_, copyErr := ImagePart(tc.media, data)
		_, adoptErr := AdoptImagePart(tc.media, data)
		var a, b *Error
		if !errors.As(copyErr, &a) || !errors.As(adoptErr, &b) || a.Kind != b.Kind || a.Message != b.Message {
			t.Fatalf("%s: ImagePart=%v AdoptImagePart=%v", name, copyErr, adoptErr)
		}
	}
	for _, size := range []int{0, MaxVideoBytes + 1} {
		data := make([]byte, size)
		_, copyErr := VideoPart(data)
		_, adoptErr := AdoptVideoPart(data)
		var a, b *Error
		if !errors.As(copyErr, &a) || !errors.As(adoptErr, &b) || a.Kind != b.Kind || a.Message != b.Message {
			t.Fatalf("video %d: VideoPart=%v AdoptVideoPart=%v", size, copyErr, adoptErr)
		}
	}
}
