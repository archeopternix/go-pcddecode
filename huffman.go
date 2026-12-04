// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted Huffman table and sequence logic from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
)

type huffmanEntry struct {
	length uint8 // zero indicates an unassigned prefix
	delta  byte  // signed two's complement
}

type huffmanTable [1 << 16]huffmanEntry

func parseHuffman(data []byte, previous *huffmanTable) (*huffmanTable, int, error) {
	if len(data) == 0 {
		return nil, 0, io.ErrUnexpectedEOF
	}
	count := int(data[0]) + 1
	size := 1 + count*4
	if len(data) < size {
		return nil, 0, io.ErrUnexpectedEOF
	}
	table := new(huffmanTable)
	for i := 0; i < count; i++ {
		entry := data[1+i*4 : 5+i*4]
		length := int(entry[0]) + 1
		if length > 16 {
			return nil, 0, fmt.Errorf("entry %d has length %d", i, length)
		}
		code := int(binary.BigEndian.Uint16(entry[1:3]))
		width := 1 << (16 - length)
		if code&(width-1) != 0 {
			return nil, 0, fmt.Errorf("entry %d has a misaligned codeword %#04x", i, code)
		}
		for j := code; j < code+width; j++ {
			if table[j].length != 0 {
				return nil, 0, fmt.Errorf("entry %d has a conflicting prefix %#04x", i, code)
			}
			table[j] = huffmanEntry{length: uint8(length), delta: entry[3]}
		}
	}
	// Some discs supply abbreviated chroma tables to reuse the previous table.
	if count < 4 && previous != nil {
		table = previous
	}
	return table, size, nil
}

type sequenceHeader struct {
	plane int // Codes from the stream, before mapping to the three planes.
	row   int
	index int
}

func (b *bitReader) readSequenceHeader(level Resolution) (sequenceHeader, error) {
	if err := b.sync(); err != nil {
		return sequenceHeader{}, err
	}
	b.consume(24)
	// The C++ decoder extracts from a register after sixteen bits of the
	// marker have been consumed. Its high byte is still FE. The next 16
	// bits hold the internal header, with eight more bits for IPE.
	if level == SixtyFourBase {
		v, err := b.take(24)
		return sequenceHeader{plane: int(v>>19) & 6, row: int(v>>6) & 0x3fff, index: int(v>>1) & 15}, err
	}
	v, err := b.take(16)
	return sequenceHeader{plane: int(v >> 14), row: int(v>>1) & 0x1fff}, err
}

func (b *bitReader) readSequence(level Resolution, h sequenceHeader, table *huffmanTable, dest []byte, strict bool, warnings *warningList) error {
	err := b.decodeDeltas(table, dest)
	if err == nil {
		return nil
	}
	detail := fmt.Sprintf("pcd: %s plane %d row %d sequence %d at byte %d bit %d", level, h.plane, h.row, h.index, b.offset/8, b.offset%8)
	if err != errInvalidCode || strict {
		return fmt.Errorf("%s: %w: %w", detail, ErrCorrupt, err)
	}
	if err := b.sync(); err != nil {
		return fmt.Errorf("%s: %w: cannot resynchronize at byte %d: %w", detail, ErrCorrupt, b.offset/8, err)
	}
	clear(dest)
	warnings.add(fmt.Sprintf("%s: %v (zeroed residuals)", detail, err))
	return nil
}

func readEnhancement(ctx context.Context, r io.ReaderAt, h header, level Resolution, strict bool, warnings *warningList) (planes, error) {
	if err := ctx.Err(); err != nil {
		return planes{}, err
	}
	tableSector, dataSector, stopSector := int64(388), int64(389), h.stop4
	numPlanes := 1
	if level == SixteenBase {
		tableSector, dataSector, stopSector = h.stop4+12, h.stop4+14, h.stop16
		if !h.monochrome {
			numPlanes = 3
		}
	}
	if (stopSector != 0 && stopSector <= dataSector) || (level == SixteenBase && h.stop4 <= 389) {
		return planes{}, fmt.Errorf("pcd: %s at sector %d: %w: invalid stage boundaries (4Base stop %d, 16Base stop %d)",
			level, dataSector, ErrCorrupt, h.stop4, h.stop16)
	}
	w, height := dimensions(level)
	offset := dataSector * sectorSize
	// At most 16 bits per sample, plus sync words, headers and padding.
	limit := int64(4 * w * height)
	if stopSector != 0 {
		limit = min(limit, stopSector*sectorSize-offset)
	}

	tableOffset := tableSector * sectorSize
	tableBytes := make([]byte, (dataSector-tableSector)*sectorSize)
	if err := readAt(r, tableBytes, tableOffset); err != nil {
		return planes{}, fmt.Errorf("pcd: %s Huffman tables: %w: %w", level, ErrCorrupt, err)
	}
	var tables [3]*huffmanTable
	var previous *huffmanTable
	for i := 0; i < numPlanes; i++ {
		if err := ctx.Err(); err != nil {
			return planes{}, err
		}
		table, n, err := parseHuffman(tableBytes, previous)
		if err != nil {
			return planes{}, fmt.Errorf("pcd: %s Huffman table %d at byte %d: %w: %w", level, i, tableOffset, ErrCorrupt, err)
		}
		tables[i], previous = table, table
		tableBytes, tableOffset = tableBytes[n:], tableOffset+int64(n)
	}

	p := planes{w: w, h: height}
	var seen [3][]bool
	missing := 0
	for i := 0; i < numPlanes; i++ {
		pw, ph := w, height
		if i != 0 {
			pw, ph = w/2, height/2
		}
		p.pixels[i] = make([]byte, pw*ph)
		seen[i] = make([]bool, ph)
		missing += ph
	}
	bits := newBitReader(ctx, io.NewSectionReader(r, offset, limit), offset)
	for {
		if err := ctx.Err(); err != nil {
			return planes{}, err
		}
		s, err := bits.readSequenceHeader(level)
		if err != nil {
			return planes{}, fmt.Errorf("pcd: %s sequence header at byte %d: %w: %w", level, bits.offset/8, ErrCorrupt, err)
		}
		if s.row == height {
			if missing != 0 {
				return planes{}, fmt.Errorf("pcd: %s end marker at byte %d: %w: %d residual rows missing", level, bits.offset/8, ErrCorrupt, missing)
			}
			return p, nil
		}
		if s.row > height || s.plane == 1 || (level == FourBase && s.plane != 0) {
			return planes{}, fmt.Errorf("pcd: %s at byte %d: %w: invalid plane %d row %d", level, bits.offset/8, ErrCorrupt, s.plane, s.row)
		}
		plane, row, width := s.plane, s.row, w
		if plane != 0 {
			if numPlanes == 1 {
				continue // A monochrome Image Pak can include unused chroma packets.
			}
			plane, row, width = plane-1, row/2, width/2
		}
		if seen[plane][row] {
			return planes{}, fmt.Errorf("pcd: %s at byte %d: %w: duplicate plane %d row %d", level, bits.offset/8, ErrCorrupt, s.plane, s.row)
		}
		if err := bits.readSequence(level, s, tables[plane], p.pixels[plane][row*width:(row+1)*width], strict, warnings); err != nil {
			return planes{}, err
		}
		seen[plane][row] = true
		missing--
	}
}
