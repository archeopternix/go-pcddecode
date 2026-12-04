// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted Huffman synchronization and decoding from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import (
	"bufio"
	"context"
	"errors"
	"io"
)

const syncWord = 0xfffffe

// bitReader keeps the unread bits in the low end of word, oldest bit first.
// The underlying reader is always limited to a single compressed region.
type bitReader struct {
	ctx    context.Context
	input  *bufio.Reader
	offset int64 // absolute bit position
	word   uint64
	bits   int
	err    error
}

func newBitReader(ctx context.Context, r io.Reader, offset int64) *bitReader {
	return &bitReader{ctx: ctx, input: bufio.NewReaderSize(r, sectorSize), offset: offset * 8}
}

func (b *bitReader) fill(n int) {
	for b.bits < n && b.err == nil {
		if b.input.Buffered() == 0 {
			if b.err = b.ctx.Err(); b.err != nil {
				return
			}
		}
		v, err := b.input.ReadByte()
		if err != nil {
			b.err = err
			return
		}
		b.word = b.word<<8 | uint64(v)
		b.bits += 8
	}
}

func (b *bitReader) peek(n int) uint32 {
	mask := uint64(1)<<n - 1
	return uint32(b.word >> (b.bits - n) & mask)
}

func (b *bitReader) consume(n int) {
	b.bits -= n
	b.offset += int64(n)
}

func (b *bitReader) take(n int) (uint32, error) {
	b.fill(n)
	if b.bits < n {
		return 0, b.err
	}
	v := b.peek(n)
	b.consume(n)
	return v, nil
}

func (b *bitReader) sync() error {
	for {
		b.fill(24)
		if b.bits < 24 {
			return b.err
		}
		window := b.peek(24)
		if window == syncWord {
			return nil
		}
		// A marker at any of the next seven positions would put twelve
		// consecutive one bits in the middle of this window.
		if window&0x00fff0 == 0x00fff0 {
			b.consume(1)
		} else {
			b.consume(8)
		}
	}
}

var errInvalidCode = errors.New("invalid Huffman codeword or premature sequence marker")

func (b *bitReader) decodeDeltas(table *huffmanTable, dest []byte) error {
	for i := range dest {
		b.fill(16)
		var index uint32
		if b.bits >= 16 {
			index = b.peek(16)
			if index == 0xffff {
				b.fill(24)
				if b.bits >= 24 && b.peek(24) == syncWord {
					return errInvalidCode
				}
			}
		} else {
			// The last code can fit without sixteen bits of lookahead.
			// A zero-extended prefix can only match if the code itself fits.
			index = b.peek(b.bits) << (16 - b.bits)
		}
		entry := table[index]
		if int(entry.length) > b.bits || (entry.length == 0 && b.bits < 16) {
			return b.err
		}
		if entry.length == 0 {
			return errInvalidCode
		}
		b.consume(int(entry.length))
		dest[i] = entry.delta
	}
	return nil
}
