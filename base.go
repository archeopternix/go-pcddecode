// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

package pcd

import (
	"context"
	"fmt"
	"io"
)

type planes struct {
	w, h   int
	pixels [3][]byte // Y, C1, C2. Chroma, when present, is half-size on both axes.
}

func readBase(ctx context.Context, r io.ReaderAt, level Resolution, monochrome bool) (planes, error) {
	sectors := [...]int64{4, 23, 96}
	offset := sectors[level-Base16] * sectorSize
	w, h := dimensions(level)
	p := planes{w: w, h: h}
	p.pixels[0] = make([]byte, w*h)
	if !monochrome {
		p.pixels[1] = make([]byte, w*h/4)
		p.pixels[2] = make([]byte, w*h/4)
	}
	pair := make([]byte, 3*w)
	for row := 0; row < h/2; row++ {
		if err := ctx.Err(); err != nil {
			return planes{}, err
		}
		if err := readAt(r, pair, offset); err != nil {
			return planes{}, fmt.Errorf("pcd: %s interleaved data row %d: %w: %w", level, row*2, ErrCorrupt, err)
		}
		copy(p.pixels[0][row*2*w:], pair[:2*w])
		if !monochrome {
			cw := w / 2
			copy(p.pixels[1][row*cw:], pair[2*w:2*w+cw])
			copy(p.pixels[2][row*cw:], pair[2*w+cw:])
		}
		offset += int64(len(pair))
	}
	return p, nil
}
