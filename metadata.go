// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted media and SBA command lookups from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

func parseMetadata(ipi []byte, warnings *warningList) Metadata {
	media := [...]string{
		"color negative", "color reversal", "color hard copy", "thermal hard copy",
		"black and white negative", "black and white reversal", "black and white hard copy",
		"internegative", "synthetic image", "chromogenic",
	}
	m := Metadata{
		SpecificationVersion: version(ipi[7:9]),
		AuthoringVersion:     version(ipi[9:11]),
		ScanTime:             unixTime(ipi[13:17]),
		ModificationTime:     unixTime(ipi[17:21]),
		ProductIdentity:      metadataText(ipi[22:42], 3, "product identity", warnings),
		ScannerVendor:        metadataText(ipi[42:62], 3, "scanner vendor", warnings),
		ScannerProduct:       metadataText(ipi[62:78], 3, "scanner product", warnings),
		ScannerFirmware:      metadataText(ipi[78:82], 3, "scanner firmware", warnings),
		ScannerFirmwareDate:  metadataText(ipi[82:90], 3, "scanner firmware date", warnings),
		ScannerSerial:        metadataText(ipi[90:110], 3, "scanner serial", warnings),
		WorkstationVendor:    metadataText(ipi[112:132], 3, "workstation vendor", warnings),
		PhotoFinisher:        metadataText(ipi[165:225], ipi[132], "photo finisher", warnings),
		CopyrightStatus:      ipi[331],
	}
	if int(ipi[21]) < len(media) {
		m.Medium = media[ipi[21]]
	}
	whole, frac := ipi[110], ipi[111]
	if whole>>4 <= 9 && whole&15 <= 9 && frac>>4 <= 9 && frac&15 <= 9 {
		m.ScannerPixelSize = float64(int(whole>>4)*10+int(whole&15)) + float64(int(frac>>4)*10+int(frac&15))/100
	}
	if string(ipi[225:228]) == "SBA" {
		m.SBASignature = "SBA"
		m.SBARevision = version(ipi[228:230])
		commands := [...]string{
			"neutral SBA on, color SBA on", "neutral SBA off, color SBA off",
			"neutral SBA on, color SBA off", "neutral SBA off, color SBA on",
		}
		if int(ipi[230]) < len(commands) {
			m.SBACommand = commands[ipi[230]]
		}
		ftn := binary.BigEndian.Uint16(ipi[325:327])
		m.FilmTermNumber = int(ftn)
		if entry, ok := lookupFilm(ftn); ok {
			m.Film = entry.name
			m.ProductCode = int(entry.product)
			m.GenerationCode = int(entry.generation)
		}
	}
	if m.CopyrightStatus == 1 {
		m.CopyrightFile = metadataText(ipi[332:344], 3, "copyright file", warnings)
	}
	m.FilmFamily, m.RecommendedProfile = classifyFilm(m)
	return m
}

func metadataText(field []byte, charset byte, name string, warnings *warningList) string {
	if i := bytes.IndexByte(field, 0); i >= 0 {
		field = field[:i]
	}
	field = bytes.Trim(field, " ")
	if len(field) == 0 {
		return ""
	}
	unknown := charset > 4
	var result strings.Builder
	for _, b := range field {
		switch {
		case b >= 0x20 && b <= 0x7e, charset == 4 && b >= 0xa0:
			result.WriteRune(rune(b))
		default:
			result.WriteRune('\uFFFD')
			unknown = true
		}
	}
	if unknown {
		warnings.add(fmt.Sprintf("pcd: header metadata: unsupported encoding in %s (character set %d)", name, charset))
	}
	return result.String()
}

func version(field []byte) string {
	if binary.BigEndian.Uint16(field) == 0xffff {
		return ""
	}
	return fmt.Sprintf("%d.%d", field[0], field[1])
}

func unixTime(field []byte) time.Time {
	seconds := binary.BigEndian.Uint32(field)
	switch seconds {
	case 0, 0xffff, 0xffffffff:
		return time.Time{}
	default:
		return time.Unix(int64(seconds), 0).UTC()
	}
}
