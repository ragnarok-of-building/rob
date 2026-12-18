package gamedata

import (
	"bufio"
	"compress/gzip"
	"encoding/gob"
	"fmt"
	"io"
)

// The web page's catalog is gob rather than JSON (tools/websplit writes it,
// cmd/web reads it): a single-threaded page decodes it about five times
// faster, which is most of the page's start. The program and the catalog
// are built together, so the format needs no versioning; the committed
// catalog stays JSON.
//
// gob gives back empty slices and maps as nil (the catalog's code treats
// them alike).

// WriteGob writes c as gzipped gob.
func WriteGob(w io.Writer, c *Catalog) error {
	zw, err := gzip.NewWriterLevel(w, gzip.BestCompression)
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(zw).Encode(c); err != nil {
		return fmt.Errorf("gamedata: %w", err)
	}
	return zw.Close()
}

// ReadGob reads a catalog WriteGob wrote, gzipped or not (a host may
// unzip it on the way).
func ReadGob(r io.Reader) (*Catalog, error) {
	br := bufio.NewReader(r)
	var src io.Reader = br
	if magic, _ := br.Peek(2); len(magic) == 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		zr, err := gzip.NewReader(br)
		if err != nil {
			return nil, fmt.Errorf("gamedata: %w", err)
		}
		src = zr
	}
	var c Catalog
	if err := gob.NewDecoder(src).Decode(&c); err != nil {
		return nil, fmt.Errorf("gamedata: %w", err)
	}
	c.ApplyLatamLimits()
	return &c, nil
}
