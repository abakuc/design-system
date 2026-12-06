// Package archive writes the ZIP, USTAR and gzip byte layouts that CPython's
// zipfile, tarfile and gzip modules write for scripts/pack.py.
package archive

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"strings"
	"unicode/utf8"

	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/zdeflate"
)

// ZipEntry is one zipfile.ZipInfo written with writestr: date_time (1980,1,1,0,0,0),
// ZIP_DEFLATED at the default level (ZipInfo carries no compress level, so zipfile
// uses Z_DEFAULT_COMPRESSION, 6) and the given external attributes.
type ZipEntry struct {
	Name         string
	Data         []byte
	ExternalAttr uint32
}

const (
	zipVersion   = 20
	createSystem = 3 // Unix
	dosDate1980  = 1<<5 | 1
)

func zipName(name string) ([]byte, uint16) {
	for i := 0; i < len(name); i++ {
		if name[i] >= 0x80 {
			return []byte(name), 0x800
		}
	}
	return []byte(name), 0
}

// Zip returns the archive zipfile.ZipFile(path, 'w') produces for entries.
func Zip(entries []ZipEntry) []byte {
	var out bytes.Buffer
	var central bytes.Buffer
	for _, e := range entries {
		if len(e.Data) >= 0x7fffffff/2 {
			panic("archive: zip64 is outside the comparison domain")
		}
		comp := zdeflate.Deflate(e.Data, 6)
		crc := crc32.ChecksumIEEE(e.Data)
		name, flags := zipName(e.Name)
		offset := uint32(out.Len())
		le := binary.LittleEndian
		h := make([]byte, 30)
		le.PutUint32(h[0:], 0x04034b50)
		le.PutUint16(h[4:], zipVersion)
		le.PutUint16(h[6:], flags)
		le.PutUint16(h[8:], 8)
		le.PutUint16(h[10:], 0)
		le.PutUint16(h[12:], dosDate1980)
		le.PutUint32(h[14:], crc)
		le.PutUint32(h[18:], uint32(len(comp)))
		le.PutUint32(h[22:], uint32(len(e.Data)))
		le.PutUint16(h[26:], uint16(len(name)))
		le.PutUint16(h[28:], 0)
		out.Write(h)
		out.Write(name)
		out.Write(comp)

		c := make([]byte, 46)
		le.PutUint32(c[0:], 0x02014b50)
		c[4] = zipVersion
		c[5] = createSystem
		le.PutUint16(c[6:], zipVersion)
		le.PutUint16(c[8:], flags)
		le.PutUint16(c[10:], 8)
		le.PutUint16(c[12:], 0)
		le.PutUint16(c[14:], dosDate1980)
		le.PutUint32(c[16:], crc)
		le.PutUint32(c[20:], uint32(len(comp)))
		le.PutUint32(c[24:], uint32(len(e.Data)))
		le.PutUint16(c[28:], uint16(len(name)))
		le.PutUint32(c[38:], e.ExternalAttr)
		le.PutUint32(c[42:], offset)
		central.Write(c)
		central.Write(name)
	}
	if len(entries) > 0xffff {
		panic("archive: zip64 is outside the comparison domain")
	}
	start := out.Len()
	out.Write(central.Bytes())
	end := make([]byte, 22)
	le := binary.LittleEndian
	le.PutUint32(end[0:], 0x06054b50)
	le.PutUint16(end[8:], uint16(len(entries)))
	le.PutUint16(end[10:], uint16(len(entries)))
	le.PutUint32(end[12:], uint32(central.Len()))
	le.PutUint32(end[16:], uint32(start))
	out.Write(end)
	return out.Bytes()
}

// TarEntry is a regular-file tarfile.TarInfo with mode, size and mtime set and
// every other field at its default.
type TarEntry struct {
	Name  string
	Data  []byte
	Mode  int64
	Mtime int64
}

const (
	blockSize  = 512
	recordSize = 20 * blockSize
)

func stn(s string, length int) []byte {
	b := []byte(s)
	if len(b) > length {
		b = b[:length]
	}
	return append(b, make([]byte, length-len(b))...)
}

func itn(n int64, digits int) []byte {
	if n < 0 || n >= int64(1)<<(3*(digits-1)) {
		pyerr.Raise("ValueError", "overflow in number field")
	}
	return append([]byte(fmt.Sprintf("%0*o", digits-1, n)), 0)
}

func posixSplitName(name string) (string, string) {
	components := strings.Split(name, "/")
	for i := 1; i < len(components); i++ {
		prefix := strings.Join(components[:i], "/")
		rest := strings.Join(components[i:], "/")
		if len(prefix) <= 155 && len(rest) <= 100 {
			return prefix, rest
		}
	}
	pyerr.Raise("ValueError", "name is too long")
	return "", ""
}

func tarHeader(e TarEntry) []byte {
	name, prefix := e.Name, ""
	if len(name) > 100 {
		prefix, name = posixSplitName(name)
	}
	if !utf8.ValidString(name) {
		panic("archive: tar names must be UTF-8")
	}
	var parts [][]byte
	parts = append(parts,
		stn(name, 100),
		itn(e.Mode&0o7777, 8),
		itn(0, 8),
		itn(0, 8),
		itn(int64(len(e.Data)), 12),
		itn(e.Mtime, 12),
		[]byte("        "),
		[]byte("0"),
		stn("", 100),
		[]byte("ustar\x0000"),
		stn("", 32),
		stn("", 32),
		stn("", 8),
		stn("", 8),
		stn(prefix, 155),
	)
	buf := bytes.Join(parts, nil)
	buf = append(buf, make([]byte, blockSize-len(buf))...)
	sum := 256
	for i, c := range buf {
		if i >= 148 && i < 156 {
			continue
		}
		sum += int(c)
	}
	chk := []byte(fmt.Sprintf("%06o\x00", sum))
	copy(buf[blockSize-364:], chk)
	return buf
}

// Tar returns the USTAR stream tarfile.open(fileobj=..., mode='w',
// format=USTAR_FORMAT) writes for entries, padded to a 10240-byte record.
func Tar(entries []TarEntry) []byte {
	var out bytes.Buffer
	for _, e := range entries {
		out.Write(tarHeader(e))
		out.Write(e.Data)
		if r := len(e.Data) % blockSize; r != 0 {
			out.Write(make([]byte, blockSize-r))
		}
	}
	out.Write(make([]byte, 2*blockSize))
	if r := out.Len() % recordSize; r != 0 {
		out.Write(make([]byte, recordSize-r))
	}
	return out.Bytes()
}

// Gzip returns gzip.GzipFile(filename=”, mode='wb', mtime=0, compresslevel=9)
// output for data.
func Gzip(data []byte) []byte {
	var out bytes.Buffer
	out.Write([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 2, 0xff})
	out.Write(zdeflate.Deflate(data, 9))
	t := make([]byte, 8)
	binary.LittleEndian.PutUint32(t[0:], crc32.ChecksumIEEE(data))
	binary.LittleEndian.PutUint32(t[4:], uint32(len(data)))
	out.Write(t)
	return out.Bytes()
}
