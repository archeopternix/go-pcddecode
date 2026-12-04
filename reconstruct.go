// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted interpolation and residual application from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import "context"

func reconstruct(ctx context.Context, previous, residuals planes) (planes, error) {
	next := planes{w: residuals.w, h: residuals.h}
	for i, source := range previous.pixels {
		if source == nil {
			continue
		}
		w, h := previous.w, previous.h
		if i != 0 {
			w, h = w/2, h/2
		}
		values, err := interpolate(ctx, source, residuals.pixels[i], w, h)
		if err != nil {
			return planes{}, err
		}
		next.pixels[i] = values
	}
	return next, nil
}

// interpolate doubles both axes with the Kodak rounding and edge extension.
// It can consume signed residuals in place once their level has been validated.
func interpolate(ctx context.Context, source, deltas []byte, w, h int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dest := deltas
	if dest == nil {
		dest = make([]byte, 4*w*h)
	}
	for y := 0; y < h; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		upper := source[y*w : (y+1)*w]
		below := min(y+1, h-1)
		lower := source[below*w : (below+1)*w]
		top := dest[4*y*w : (4*y+2)*w]
		bottom := dest[(4*y+2)*w : (4*y+4)*w]
		for x := 0; x < w; x++ {
			right := min(x+1, w-1)
			a, b := int(upper[x]), int(upper[right])
			c, d := int(lower[x]), int(lower[right])
			// Newly allocated destinations contain zero residuals.
			top[2*x] = addDelta(a, top[2*x])
			top[2*x+1] = addDelta((a+b+1)>>1, top[2*x+1])
			bottom[2*x] = addDelta((a+c+1)>>1, bottom[2*x])
			bottom[2*x+1] = addDelta((a+b+c+d+2)>>2, bottom[2*x+1])
		}
	}
	return dest, nil
}

func addDelta(value int, delta byte) byte {
	return byte(min(255, max(0, value+int(int8(delta)))))
}
