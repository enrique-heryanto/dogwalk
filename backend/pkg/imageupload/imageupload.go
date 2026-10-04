package imageupload

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
)

// sniffLen is what http.DetectContentType inspects.
const sniffLen = 512

var (
	ErrEmpty           = errors.New("imageupload: file is empty")
	ErrUnsupportedType = errors.New("imageupload: unsupported image type")
	// ErrRead wraps a failure reading the upload itself (not a client error).
	ErrRead = errors.New("imageupload: read failed")
)

// allowedTypes maps a *sniffed* media type to the extension we store it
// under. The client's Content-Type header and filename are both ignored.
var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Prepare validates r as an image by its actual bytes and returns a random,
// server-controlled path under dir plus a reader yielding the complete file.
//
// It returns ErrEmpty or ErrUnsupportedType for a bad upload, an error
// wrapping ErrRead if reading r failed, and any other error if generating the
// filename failed.
func Prepare(r io.Reader, dir string) (string, io.Reader, error) {
	// An image shorter than sniffLen is normal - a 156-byte PNG is valid - so a
	// short read is not a failure. ReadFull reports a partial read as
	// io.ErrUnexpectedEOF and a read of nothing at all as io.EOF; neither means
	// the transport broke, so both fall through to the length check rather than
	// the error branch. That leaves n as the only thing separating an empty
	// upload from a small one. (errors.Is(err, io.EOF) would work identically,
	// since ReadFull only reports plain EOF when it read zero bytes.)
	head := make([]byte, sniffLen)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", nil, fmt.Errorf("%w: %w", ErrRead, err)
	}
	if n == 0 {
		return "", nil, ErrEmpty
	}

	ext, ok := allowedTypes[http.DetectContentType(head[:n])]
	if !ok {
		return "", nil, ErrUnsupportedType
	}

	relPath, err := randomPath(dir, ext)
	if err != nil {
		return "", nil, err
	}

	// The sniff above consumed the first n bytes, so replay them ahead of the
	// remainder to hand the caller the complete file. This is not avoiding a
	// buffer: for a multipart upload, ParseMultipartForm has already read the
	// whole part into memory by the time a handler gets here, bounded by
	// middleware.MaxBodySize (well under Gin's 32 MiB spill-to-disk threshold,
	// so the part is always an in-memory reader). What this avoids is copying
	// those bytes a second time.
	return relPath, io.MultiReader(bytes.NewReader(head[:n]), r), nil
}

// randomPath builds a random filename under dir. The client's filename is
// never used, so it can't influence where the file lands, and the extension
// comes from the sniffed type rather than what was uploaded.
func randomPath(dir, ext string) (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("imageupload: generate filename: %w", err)
	}

	return path.Join(dir, hex.EncodeToString(buf[:])+ext), nil
}
