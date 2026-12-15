package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

func TestImageLifecycle(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	files := []imagePart{{"image/png", buf.Bytes()}}
	if validateImages(files) != nil || validateImages(make([]imagePart, 7)) == nil {
		t.Fatal("validation")
	}
	args, cleanup, err := imageArgs(files)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	path := args[0][1:]
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, buf.Bytes()) {
		t.Fatal("image missing")
	}
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("temporary file retained")
	}
	files[0].Type = "image/jpeg"
	if validateImages(files) == nil {
		t.Fatal("incorrect type accepted")
	}
}
