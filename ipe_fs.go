// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

package pcd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func discoverIPE(ctx context.Context, imagePath string) (*os.Root, error) {
	absolute, err := filepath.Abs(imagePath)
	if err != nil {
		return nil, fmt.Errorf("pcd: 64Base IPE: %w", err)
	}
	images := filepath.Dir(absolute)
	if !strings.EqualFold(filepath.Base(images), "IMAGES") {
		return nil, nil
	}
	stem := strings.TrimSuffix(filepath.Base(absolute), filepath.Ext(absolute))
	if stem == "" || stem == "." || stem == ".." {
		return nil, nil
	}
	disc, err := os.OpenRoot(filepath.Dir(images))
	if err != nil {
		return nil, fmt.Errorf("pcd: 64Base IPE: %w", err)
	}
	defer disc.Close()
	dir := "."
	for i, component := range [...]string{"IPE", stem, "64BASE"} {
		entry, err := findIPEEntry(ctx, disc.FS(), filepath.ToSlash(dir), component)
		if errors.Is(err, fs.ErrNotExist) && i < 2 {
			return nil, nil // There is no companion for this particular image.
		}
		if err != nil {
			return nil, fmt.Errorf("pcd: 64Base IPE directory %q: %w: %w", component, ErrCorrupt, err)
		}
		if !entry.IsDir() || entry.Type()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("pcd: 64Base IPE directory %q: %w: expected a directory", entry.Name(), ErrCorrupt)
		}
		dir = filepath.Join(dir, entry.Name())
	}
	root, err := disc.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("pcd: 64Base IPE directory: %w: %w", ErrCorrupt, err)
	}
	return root, nil
}

func findIPEEntry(ctx context.Context, fsys fs.FS, directory, name string) (fs.DirEntry, error) {
	file, err := fsys.Open(directory)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	dir, ok := file.(fs.ReadDirFile)
	if !ok {
		return nil, fs.ErrNotExist
	}
	var match fs.DirEntry
	ambiguous := false
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		entries, err := dir.ReadDir(64)
		for _, entry := range entries {
			if entry.Name() == name {
				return entry, nil
			}
			if strings.EqualFold(entry.Name(), name) {
				ambiguous = match != nil
				match = entry
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			return nil, io.ErrNoProgress
		}
	}
	if ambiguous {
		return nil, fmt.Errorf("ambiguous case-insensitive match for %q", name)
	}
	if match == nil {
		return nil, fs.ErrNotExist
	}
	return match, nil
}

func openIPEFile(ctx context.Context, fsys fs.FS, name string) (fs.File, fs.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	open := fsys.Open
	if links, ok := fsys.(fs.ReadLinkFS); ok {
		open = func(path string) (fs.File, error) {
			info, err := links.Lstat(path)
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%q is not a regular file", path)
			}
			return fsys.Open(path)
		}
	}
	file, err := open(name)
	if errors.Is(err, fs.ErrNotExist) {
		entry, lookupErr := findIPEEntry(ctx, fsys, ".", name)
		if lookupErr != nil {
			return nil, nil, lookupErr
		}
		if !entry.Type().IsRegular() {
			return nil, nil, fmt.Errorf("%q is not a regular file", entry.Name())
		}
		name = entry.Name()
		file, err = open(name)
	}
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%q is not a regular file", name)
	}
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	return file, info, nil
}
