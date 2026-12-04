# go-pcddecode

A dependency-free Go 1.27 library for reading Kodak Photo CD Image Paks and
Pro Photo CD 64Base extensions. It returns standard Go images and typed
metadata. The decoder runs synchronously, supports context cancellation, and
builds with `CGO_ENABLED=0`.

## Decode an image

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/archeopternix/go-pcddecode"
)

func main() {
	result, err := pcd.DecodeFile(context.Background(), "PHOTO_CD/IMAGES/IMG0001.PCD", pcd.Options{
		Resolution: pcd.SixteenBase,
		BitDepth:   pcd.Depth8,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.Resolution, result.Image.Bounds())
}
```

- `DecodeFile(ctx, path, opts)` opens the Image Pak and looks for Pro Photo CD
  companion files when the resolution is `Auto` or `SixtyFourBase`.
- `Decode(ctx, source, opts)` accepts an `io.ReaderAt` in `Source.Image` and an
  optional `fs.FS` in `Source.IPE` rooted at the directory containing `INFO.IC`.
  The caller retains ownership of both inputs.

Zero options select the highest available native level, 16-bit sRGB D65,
and recovery with warnings. The result reports the actual decoded resolution
and includes the oriented image. If no 64Base companion is found, the result
warns when the header advertises IPE or 64Base was explicitly requested.

## Metadata APIs

- `ReadMetadata(reader)` returns typed header metadata, including the original
  orientation code, scanner and film information, and the advertised internal
  resolution. It preserves the film term number from a valid SBA block even
  when the film is unknown.
- `DecodeConfig(reader)` returns the oriented dimensions of the advertised
  internal level and the default `color.NRGBA64Model`.

Both functions read only the main image header. For the complete API and
decoding behavior, run `go doc .` from this repository. Format tables and
recorded compatibility results are available in the format reference.
[Package documentation](doc.go) ·
[Photo CD format reference](docs/pcd_decode_go_concept_v1.1.md)

## License

Andreas Eisner wrote the Go implementation. The decoder as a whole is
distributed under GPL-2.0-only. Inherited code and lookup tables retain
their original GPL-2.0-or-later grant. See
[LICENSE](LICENSE) for the license text and [NOTICE](NOTICE) for attribution.

For any binary release, include `LICENSE` and `NOTICE` and provide the complete
corresponding source for that exact build, including any scripts used to
compile or install it. For downloadable binaries, make the corresponding
source available alongside them.
