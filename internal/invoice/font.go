package invoice

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ttfTable struct {
	tag      [4]byte
	checksum uint32
	offset   uint32
	length   uint32
	data     []byte
}

func LoadFontFace(path string, index int) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read font %q: %w", path, err)
	}
	if len(data) >= 4 && string(data[:4]) == "ttcf" {
		return ExtractTTCFace(data, index)
	}
	if index != 0 {
		return nil, fmt.Errorf("font %q is not a collection; index must be 0", path)
	}
	return data, nil
}

func ExtractTTCFace(data []byte, index int) ([]byte, error) {
	if len(data) < 12 || string(data[:4]) != "ttcf" {
		return nil, fmt.Errorf("not a TrueType Collection")
	}
	if index < 0 {
		return nil, fmt.Errorf("font collection index must not be negative")
	}
	numFonts := int(binary.BigEndian.Uint32(data[8:12]))
	if index >= numFonts {
		return nil, fmt.Errorf("font collection index %d out of range; collection has %d faces", index, numFonts)
	}
	offsetTableEnd := 12 + numFonts*4
	if offsetTableEnd > len(data) {
		return nil, fmt.Errorf("invalid font collection offset table")
	}

	faceOffset := int(binary.BigEndian.Uint32(data[12+index*4 : 16+index*4]))
	if faceOffset < 0 || faceOffset+12 > len(data) {
		return nil, fmt.Errorf("invalid font face offset %d", faceOffset)
	}

	numTables := int(binary.BigEndian.Uint16(data[faceOffset+4 : faceOffset+6]))
	tableDirStart := faceOffset + 12
	tableDirEnd := tableDirStart + numTables*16
	if numTables <= 0 || tableDirEnd > len(data) {
		return nil, fmt.Errorf("invalid font table directory")
	}

	tables := make([]ttfTable, 0, numTables)
	for i := 0; i < numTables; i++ {
		record := tableDirStart + i*16
		var table ttfTable
		copy(table.tag[:], data[record:record+4])
		table.offset = binary.BigEndian.Uint32(data[record+8 : record+12])
		table.length = binary.BigEndian.Uint32(data[record+12 : record+16])
		tableStart := int(table.offset)
		tableEnd := tableStart + int(table.length)
		if tableStart < 0 || tableEnd < tableStart || tableEnd > len(data) {
			return nil, fmt.Errorf("invalid %s table bounds", string(table.tag[:]))
		}
		table.data = append([]byte(nil), data[tableStart:tableEnd]...)
		if string(table.tag[:]) == "head" && len(table.data) >= 12 {
			for j := 8; j < 12; j++ {
				table.data[j] = 0
			}
		}
		table.checksum = tableChecksum(table.data)
		tables = append(tables, table)
	}

	outLen := 12 + len(tables)*16
	for i := range tables {
		outLen = align4(outLen)
		tables[i].offset = uint32(outLen)
		outLen += align4(int(tables[i].length))
	}

	out := make([]byte, outLen)
	copy(out[:12], data[faceOffset:faceOffset+12])
	for i, table := range tables {
		record := 12 + i*16
		copy(out[record:record+4], table.tag[:])
		binary.BigEndian.PutUint32(out[record+4:record+8], table.checksum)
		binary.BigEndian.PutUint32(out[record+8:record+12], table.offset)
		binary.BigEndian.PutUint32(out[record+12:record+16], table.length)
		copy(out[int(table.offset):int(table.offset)+len(table.data)], table.data)
	}

	adjustment := uint32(0xB1B0AFBA - tableChecksum(out))
	for _, table := range tables {
		if string(table.tag[:]) == "head" && table.length >= 12 {
			binary.BigEndian.PutUint32(out[int(table.offset)+8:int(table.offset)+12], adjustment)
			break
		}
	}

	return out, nil
}

func isTTCPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".ttc")
}

func align4(n int) int {
	return (n + 3) &^ 3
}

func tableChecksum(data []byte) uint32 {
	var sum uint32
	for i := 0; i < len(data); i += 4 {
		var chunk [4]byte
		copy(chunk[:], data[i:min(i+4, len(data))])
		sum += binary.BigEndian.Uint32(chunk[:])
	}
	return sum
}
