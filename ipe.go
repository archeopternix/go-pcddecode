// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted 64Base index parsing and sequence grouping from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
)

const (
	maxIPEIndex = 16 << 20
	// A complete 64Base luma plane at 16 bits per residual is 48 MiB.
	maxIPEFile = 80 << 20
)

type ipeFile struct {
	name string
	size int64
}

type ipeGroup struct {
	offset     int64
	lastOffset int64
	count      int
}

type ipeLayer struct {
	width, height      int
	column             int
	samplesPerSequence int
	stride, rows       int
	table              *huffmanTable
	groups             [10][]ipeGroup
}

func readIPE(ctx context.Context, fsys fs.FS, monochrome, strict bool, warnings *warningList) (planes, error) {
	data, err := readIPEIndex(ctx, fsys)
	if err != nil {
		return planes{}, fmt.Errorf("pcd: 64Base INFO.IC: %w: %w", ErrCorrupt, err)
	}
	w, h := dimensions(SixtyFourBase)
	layers, files, err := parseIPEIndex(ctx, data, w, h, monochrome)
	if err != nil {
		return planes{}, fmt.Errorf("pcd: 64Base INFO.IC: %w: %w", ErrCorrupt, err)
	}

	p := planes{w: w, h: h}
	for i, layer := range layers {
		p.pixels[i], err = readIPELayer(ctx, fsys, layer, files, i, strict, warnings)
		if err != nil {
			return planes{}, fmt.Errorf("pcd: 64Base IPE layer %d: %w: %w", i, ErrCorrupt, err)
		}
	}
	return p, nil
}

func readIPEIndex(ctx context.Context, fsys fs.FS) ([]byte, error) {
	f, info, err := openIPEFile(ctx, fsys, "INFO.IC")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info.Size() > maxIPEIndex {
		return nil, fmt.Errorf("index exceeds %d bytes", maxIPEIndex)
	}
	// Read fixed-size chunks to support streaming FS files and cancellation.
	var buffer bytes.Buffer
	var chunk [sectorSize]byte
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := f.Read(chunk[:])
		if buffer.Len()+n > maxIPEIndex {
			return nil, fmt.Errorf("index exceeds %d bytes", maxIPEIndex)
		}
		buffer.Write(chunk[:n])
		switch err {
		case nil:
			if n == 0 {
				return nil, io.ErrNoProgress
			}
		case io.EOF:
			return buffer.Bytes(), nil
		default:
			return nil, err
		}
	}
}

func parseIPEIndex(ctx context.Context, data []byte, w, h int, monochrome bool) ([]ipeLayer, []ipeFile, error) {
	const headerSize = 60
	if len(data) < headerSize {
		return nil, nil, io.ErrUnexpectedEOF
	}
	var sections [4]int
	for i := range sections {
		offset := uint64(binary.BigEndian.Uint32(data[44+4*i:]))
		if offset < headerSize || offset >= uint64(len(data)) {
			return nil, nil, fmt.Errorf("section %d offset %d outside index", i, offset)
		}
		sections[i] = int(offset)
		if slices.Contains(sections[:i], int(offset)) {
			return nil, nil, fmt.Errorf("duplicate index section offset %d", offset)
		}
	}
	var ends [4]int
	for i, offset := range sections {
		ends[i] = len(data)
		for _, other := range sections {
			if other > offset {
				ends[i] = min(ends[i], other)
			}
		}
	}
	descOffset, fileOffset, pointerOffset, tableOffset := sections[0], sections[1], sections[2], sections[3]
	desc, names := data[descOffset:ends[0]], data[fileOffset:ends[1]]
	if len(desc) < 2 || len(names) < 2 {
		return nil, nil, io.ErrUnexpectedEOF
	}
	layerCount := int(binary.BigEndian.Uint16(desc))
	fileCount := int(binary.BigEndian.Uint16(names))
	if layerCount != 1 && layerCount != 3 {
		return nil, nil, fmt.Errorf("invalid layer count %d at byte %d", layerCount, descOffset)
	}
	if monochrome {
		layerCount = 1
	}
	if fileCount < layerCount || fileCount > 10 {
		return nil, nil, fmt.Errorf("invalid file count %d at byte %d", fileCount, fileOffset)
	}
	if len(names) < 2+fileCount*16 {
		return nil, nil, fmt.Errorf("filenames at byte %d: %w", fileOffset, io.ErrUnexpectedEOF)
	}
	files := make([]ipeFile, fileCount)
	for i := range files {
		record := names[2+i*16 : 18+i*16]
		name, err := ipeFilename(record[:12])
		if err != nil {
			return nil, nil, fmt.Errorf("filename %d at byte %d: %w", i, fileOffset+2+i*16, err)
		}
		for _, previous := range files[:i] {
			if strings.EqualFold(previous.name, name) {
				return nil, nil, fmt.Errorf("duplicate extension filename %q", name)
			}
		}
		size := int64(binary.BigEndian.Uint32(record[12:]))
		if size > maxIPEFile {
			return nil, nil, fmt.Errorf("file %q declares size %d above the %d byte limit", name, size, maxIPEFile)
		}
		files[i] = ipeFile{name: name, size: size}
	}

	layers := make([]ipeLayer, layerCount)
	desc = desc[2:]
	descOffset += 2
	nextTable := tableOffset
	var previous *huffmanTable
	for i := range layers {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		layer := &layers[i]
		if len(desc) < 28 {
			return nil, nil, fmt.Errorf("layer %d at byte %d: %w", i, descOffset, io.ErrUnexpectedEOF)
		}
		length := int(binary.BigEndian.Uint16(desc))
		if length < 28 || length > len(desc) {
			return nil, nil, fmt.Errorf("layer %d at byte %d: invalid descriptor length %d", i, descOffset, length)
		}
		layer.stride, layer.rows = w, h
		layer.width = int(binary.BigEndian.Uint16(desc[4:]))
		layer.height = int(binary.BigEndian.Uint16(desc[6:]))
		layer.column = int(binary.BigEndian.Uint16(desc[8:]))
		if i != 0 {
			layer.stride, layer.rows = w/2, h/2
			layer.column /= 2
		}
		if layer.width == 0 || layer.width+layer.column > layer.stride || layer.height == 0 || layer.height > layer.rows {
			return nil, nil, fmt.Errorf("layer %d at byte %d: invalid geometry %dx%d at column %d",
				i, descOffset, layer.width, layer.height, layer.column)
		}
		count := layer.width * layer.height
		sampleCount := uint64(binary.BigEndian.Uint32(desc[10:]))
		if sampleCount == 0 || sampleCount > uint64(count) || uint64(count)%sampleCount != 0 {
			return nil, nil, fmt.Errorf("layer %d at byte %d: invalid sequence length %d", i, descOffset, sampleCount)
		}
		layer.samplesPerSequence = int(sampleCount)
		sequenceCount := count / layer.samplesPerSequence
		if sequenceCount > layer.height*16 {
			return nil, nil, fmt.Errorf("layer %d requires too many sequences (%d) for %d rows", i, sequenceCount, layer.height)
		}
		pointer := uint64(binary.BigEndian.Uint32(desc[14:]))
		if pointer < uint64(pointerOffset) || pointer+uint64(sequenceCount)*6 > uint64(ends[2]) {
			return nil, nil, fmt.Errorf("layer %d pointer records at byte %d outside pointer section", i, pointer)
		}
		if err := parseIPEPointers(layer, files, data[int(pointer):int(pointer)+sequenceCount*6], int(pointer)); err != nil {
			return nil, nil, fmt.Errorf("layer %d: %w", i, err)
		}
		table := uint64(binary.BigEndian.Uint32(desc[18:]))
		if table != 0 {
			if table < uint64(nextTable) || table >= uint64(ends[3]) {
				return nil, nil, fmt.Errorf("layer %d Huffman table at byte %d outside available table region", i, table)
			}
			nextTable = int(table)
		}
		codebook, used, err := parseHuffman(data[nextTable:ends[3]], previous)
		if err != nil {
			return nil, nil, fmt.Errorf("layer %d Huffman table at byte %d: %w", i, nextTable, err)
		}
		layer.table, previous = codebook, codebook
		nextTable += used
		desc, descOffset = desc[length:], descOffset+length
	}
	return layers, files, nil
}

func ipeFilename(raw []byte) (string, error) {
	if i := bytes.IndexByte(raw, 0); i >= 0 {
		if len(bytes.Trim(raw[i:], "\x00 ")) != 0 {
			return "", fmt.Errorf("unexpected bytes after filename terminator")
		}
		raw = raw[:i]
	}
	name := string(bytes.TrimRight(raw, " "))
	if !fs.ValidPath(name) || name == "." || strings.HasSuffix(name, ".") ||
		strings.ContainsAny(name, "\\/:\"<>|?*") {
		return "", fmt.Errorf("invalid IPE filename %q", name)
	}
	for _, b := range []byte(name) {
		if b < 0x20 || b > 0x7e {
			return "", fmt.Errorf("invalid IPE filename %q", name)
		}
	}
	return name, nil
}

func parseIPEPointers(layer *ipeLayer, files []ipeFile, pointers []byte, base int) error {
	lastFile := -1
	for at := 0; at < len(pointers); at += 6 {
		file := int(binary.BigEndian.Uint16(pointers[at:]))
		offset := int64(binary.BigEndian.Uint32(pointers[at+2:]))
		if file >= len(files) || offset >= maxIPEFile || (files[file].size != 0 && offset >= files[file].size) {
			return fmt.Errorf("invalid file %d offset %d in pointer at byte %d", file, offset, base+at)
		}
		groups := layer.groups[file]
		switch {
		case file == lastFile:
			group := &groups[len(groups)-1]
			if offset < group.lastOffset {
				return fmt.Errorf("descending pointer offset at byte %d", base+at)
			}
			group.lastOffset = offset
			group.count++
		default:
			if len(groups) > 0 && offset <= groups[len(groups)-1].lastOffset {
				return fmt.Errorf("overlapping pointer groups at byte %d", base+at)
			}
			layer.groups[file] = append(groups, ipeGroup{offset: offset, lastOffset: offset, count: 1})
		}
		lastFile = file
	}
	return nil
}

func readIPELayer(ctx context.Context, fsys fs.FS, layer ipeLayer, files []ipeFile, plane int, strict bool, warnings *warningList) ([]byte, error) {
	output := make([]byte, layer.stride*layer.rows)
	count := layer.width * layer.height / layer.samplesPerSequence
	starts := make([]int, 0, count)

	for i, file := range files {
		if len(layer.groups[i]) == 0 {
			continue
		}
		var err error
		starts, err = readIPEGroups(ctx, fsys, file, layer.groups[i], layer, plane, output, starts, strict, warnings)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.name, err)
		}
	}
	// The index declares the extent of the active area. A cropped scan may
	// leave margins predicted from 16Base, but every active sample must be
	// covered once by the coordinates in its sequence headers.
	slices.Sort(starts)
	if len(starts) != count || starts[0]%layer.width != 0 {
		return nil, fmt.Errorf("incomplete residual coverage")
	}
	for i, start := range starts {
		if start != starts[0]+i*layer.samplesPerSequence {
			return nil, fmt.Errorf("missing or overlapping residuals near sample %d of the active area", i*layer.samplesPerSequence)
		}
	}
	return output, nil
}

func readIPEGroups(ctx context.Context, fsys fs.FS, record ipeFile, groups []ipeGroup, layer ipeLayer, plane int, output []byte, starts []int, strict bool, warnings *warningList) ([]int, error) {
	file, info, err := openIPEFile(ctx, fsys, record.name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	end := info.Size()
	if end <= 0 || end > maxIPEFile || (record.size != 0 && end < record.size) {
		return nil, fmt.Errorf("invalid file size %d (index declares %d)", end, record.size)
	}
	if record.size != 0 {
		end = record.size
	}
	var position int64
	for i, group := range groups {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		stop := end
		if i+1 < len(groups) {
			stop = min(stop, groups[i+1].offset)
		}
		if group.offset < position || group.lastOffset >= stop {
			return nil, fmt.Errorf("invalid compressed range [%d, %d)", group.offset, stop)
		}
		if err := advanceIPEFile(ctx, file, position, group.offset); err != nil {
			return nil, fmt.Errorf("seek to byte %d: %w", group.offset, err)
		}
		remaining := &io.LimitedReader{R: file, N: stop - group.offset}
		bits := newBitReader(ctx, remaining, group.offset)
		for range group.count {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			s, err := bits.readSequenceHeader(SixtyFourBase)
			if err != nil {
				return nil, fmt.Errorf("sequence header at byte %d: %w", bits.offset/8, err)
			}
			// IPE uses plane 4 for C2 and encodes chroma rows directly
			// in chroma coordinates. The descriptor offset is in luma pixels.
			column := layer.column + s.index*layer.samplesPerSequence
			start := s.row*layer.stride + column
			if s.plane != plane*2 || s.row >= layer.rows || column >= layer.column+layer.width ||
				start+layer.samplesPerSequence > len(output) ||
				(layer.width != layer.stride && column+layer.samplesPerSequence > layer.column+layer.width) {
				return nil, fmt.Errorf("invalid plane %d row %d sequence %d at byte %d", s.plane, s.row, s.index, bits.offset/8)
			}
			if err := bits.readSequence(SixtyFourBase, s, layer.table, output[start:start+layer.samplesPerSequence], strict, warnings); err != nil {
				return nil, err
			}
			starts = append(starts, s.row*layer.width+column-layer.column)
		}
		position = stop - remaining.N
	}
	return starts, nil
}

func advanceIPEFile(ctx context.Context, file fs.File, from, to int64) error {
	if from == to {
		return nil
	}
	if seeker, ok := file.(io.Seeker); ok {
		_, err := seeker.Seek(to, io.SeekStart)
		return err
	}
	var chunk [16 << 10]byte
	for from < to {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := file.Read(chunk[:min(int64(len(chunk)), to-from)])
		from += int64(n)
		if err != nil && !(err == io.EOF && from == to) {
			return err
		}
		if n == 0 {
			return io.ErrNoProgress
		}
	}
	return nil
}
