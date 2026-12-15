# Third-party code

`internal/x2/patch.go`, `internal/fsb/reader.go`, `internal/fsb/remux.go`, and
`internal/x5/decode.go` are vendored verbatim (comments and all) from
[lucasew/garotafitness](https://github.com/lucasew/garotafitness), as of 2026-10-18, under the MIT License:

```
Copyright 2026 lucasew

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

These files implement FitGirl's `x2.exe` (sparse byte patch), `fsb.exe`
(Ogg Vorbis to FSB5 remux) and `x5.exe`/`hpatchz.exe` (uncompressed HDIFF13
patch) formats.

`internal/x6/merge.go` and `main.go` are original work, licensed under the
project's GPL-3.0-or-later.
