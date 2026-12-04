// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

package pcd

import (
	"encoding/binary"
	"fmt"
	"io"
)

const sectorSize = 2048

type header struct {
	metadata   Metadata
	stop4      int64 // sectors
	stop16     int64
	monochrome bool
}

func readHeader(r io.ReaderAt, warnings *warningList) (header, error) {
	if r == nil {
		return header{}, fmt.Errorf("pcd: header: %w: nil reader", ErrInvalidFormat)
	}
	var packed [3 * sectorSize]byte
	if err := readAt(r, packed[:], 0); err != nil {
		return header{}, fmt.Errorf("pcd: header: %w: %w", ErrInvalidFormat, err)
	}
	if string(packed[:7]) == "PCD_OPA" {
		return header{}, fmt.Errorf("pcd: header: %w: overview image pack", ErrUnsupported)
	}
	ipi := packed[sectorSize : sectorSize+1536]
	if string(ipi[:7]) != "PCD_IPI" {
		return header{}, fmt.Errorf("pcd: header at byte %d: %w: missing PCD_IPI signature", sectorSize, ErrInvalidFormat)
	}
	const attributesOffset = sectorSize + 1536
	ica := packed[attributesOffset:]
	if ica[9] != 1 {
		return header{}, fmt.Errorf("pcd: header at byte %d: %w: interleave ratio %d", attributesOffset+9, ErrUnsupported, ica[9])
	}
	attributes := ica[2]
	internal := (attributes >> 2) & 3
	if internal > 2 {
		return header{}, fmt.Errorf("pcd: header at byte %d: %w: reserved resolution code %d", attributesOffset+2, ErrUnsupported, internal)
	}
	h := header{
		metadata:   parseMetadata(ipi, warnings),
		stop4:      int64(binary.BigEndian.Uint16(ica[3:5])),
		stop16:     int64(binary.BigEndian.Uint16(ica[5:7])),
		monochrome: ipi[21] >= 4 && ipi[21] <= 6,
	}
	h.metadata.Orientation = int(attributes & 3)
	h.metadata.MaxResolution = Base + Resolution(internal)
	h.metadata.CompressionClass = int((attributes>>5)&3) + 1
	h.metadata.IPEAdvertised = attributes&0x10 != 0
	w, height := dimensions(h.metadata.MaxResolution)
	h.metadata.Width, h.metadata.Height = orientedSize(w, height, h.metadata.Orientation)
	return h, nil
}

func readAt(r io.ReaderAt, dst []byte, offset int64) error {
	n, err := r.ReadAt(dst, offset)
	if n == len(dst) && (err == nil || err == io.EOF) {
		return nil
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}
	return fmt.Errorf("byte %d: read %d of %d bytes: %w", offset, n, len(dst), err)
}
