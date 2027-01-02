package isofile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

const (
	sectorSize       = 2048
	descriptorSector = 16
	maxDescriptors   = 64
	maxRootFolder    = 1 << 20
	maxAdded         = 1 << 20

	volumeSectors = 80
	rootRecord    = 156
	rootRecordLen = 34

	recordExtent = 2
	recordLength = 10
	recordNames  = 32
	recordHeader = 33
	rockRidgePX  = 36
	regularFile  = 0o100444
)

var ErrNotSupported = errors.New("this ISO has a layout that Bootimus cannot add a file to")

type record struct {
	raw  []byte
	id   string
	name string
}

func WithRootFile(source io.ReaderAt, size int64, name string, content []byte) (*io.SectionReader, error) {
	if len(content) > maxAdded || name == "" || strings.ContainsAny(name, "/\x00") || len(name) > 100 {
		return nil, errors.New("this file cannot be added to an ISO")
	}
	position, descriptor, err := primaryDescriptor(source)
	if err != nil {
		return nil, err
	}
	root := descriptor[rootRecord : rootRecord+rootRecordLen]
	folderSize := int64(binary.LittleEndian.Uint32(root[recordLength:]))
	if folderSize <= 0 || folderSize > maxRootFolder || folderSize%sectorSize != 0 {
		return nil, ErrNotSupported
	}
	folder := make([]byte, folderSize)
	if _, err := source.ReadAt(folder, int64(binary.LittleEndian.Uint32(root[recordExtent:]))*sectorSize); err != nil {
		return nil, fmt.Errorf("read the root folder of the ISO: %w", err)
	}
	records, err := readRecords(folder)
	if err != nil {
		return nil, err
	}
	folderSector := (size + sectorSize - 1) / sectorSize
	records, err = addRecord(records, name, len(content))
	if err != nil {
		return nil, err
	}
	folderLength := packedLength(records)
	contentSector := folderSector + folderLength/sectorSize
	total := contentSector + (int64(len(content))+sectorSize-1)/sectorSize
	if total > 1<<32-1 {
		return nil, ErrNotSupported
	}
	for i := range records {
		switch {
		case i < 2:
			setExtent(records[i].raw, folderSector, folderLength)
		case records[i].name == name:
			setExtent(records[i].raw, contentSector, int64(len(content)))
		}
	}
	tail := make([]byte, (total-folderSector)*sectorSize)
	pack(tail, records)
	copy(tail[folderLength:], content)
	setExtent(root, folderSector, folderLength)
	setBoth32(descriptor[volumeSectors:], uint32(total))

	combined := &overlay{source: source, size: size, patchAt: position, patch: descriptor, tailAt: folderSector * sectorSize, tail: tail}
	return io.NewSectionReader(combined, 0, total*sectorSize), nil
}

func primaryDescriptor(source io.ReaderAt) (int64, []byte, error) {
	for i := range int64(maxDescriptors) {
		position := (descriptorSector + i) * sectorSize
		sector := make([]byte, sectorSize)
		if _, err := source.ReadAt(sector, position); err != nil {
			return 0, nil, fmt.Errorf("read the ISO: %w", err)
		}
		if string(sector[1:6]) != "CD001" || sector[0] == 255 {
			break
		}
		if sector[0] == 1 {
			return position, sector, nil
		}
	}
	return 0, nil, ErrNotSupported
}

func readRecords(folder []byte) ([]record, error) {
	var records []record
	for offset := 0; offset < len(folder); {
		length := int(folder[offset])
		if length == 0 {
			offset = (offset/sectorSize + 1) * sectorSize
			continue
		}
		if offset%sectorSize+length > sectorSize || length < recordHeader+1 {
			return nil, ErrNotSupported
		}
		raw := slices.Clone(folder[offset : offset+length])
		end := recordHeader + int(raw[recordNames])
		if end > length {
			return nil, ErrNotSupported
		}
		item := record{raw: raw, id: string(raw[recordHeader:end])}
		if end+(1-int(raw[recordNames])%2) > length {
			return nil, ErrNotSupported
		}
		eachField(item.fields(), func(kind string, field []byte) {
			if kind == "NM" && len(field) > 5 {
				item.name += string(field[5:])
			}
		})
		records = append(records, item)
		offset += length
	}
	if len(records) < 2 || records[0].id != "\x00" || records[1].id != "\x01" || !bytes.Contains(records[0].raw, []byte("SP\x07\x01\xbe\xef")) {
		return nil, ErrNotSupported
	}
	return records, nil
}

func eachField(fields []byte, visit func(kind string, field []byte)) {
	for len(fields) >= 4 {
		length := int(fields[2])
		if length < 4 || length > len(fields) {
			return
		}
		visit(string(fields[:2]), fields[:length])
		fields = fields[length:]
	}
}

func (r record) fields() []byte {
	length := int(r.raw[recordNames])
	return r.raw[recordHeader+length+(1-length%2):]
}

func addRecord(records []record, name string, length int) ([]record, error) {
	records = slices.DeleteFunc(records, func(r record) bool { return r.name == name })
	id := ""
	for n := range 100 {
		id = fmt.Sprintf("BOOTIM%02d.;1", n)
		if !slices.ContainsFunc(records, func(r record) bool { return r.id == id }) {
			break
		}
	}
	var raw bytes.Buffer
	raw.Write(make([]byte, recordHeader))
	raw.WriteString(id)
	if len(id)%2 == 0 {
		raw.WriteByte(0)
	}
	raw.WriteString("PX")
	raw.Write([]byte{rockRidgePX, 1})
	for _, value := range []uint32{regularFile, 1, 0, 0} {
		field := make([]byte, 8)
		setBoth32(field, value)
		raw.Write(field)
	}
	raw.WriteString("NM")
	raw.Write([]byte{byte(5 + len(name)), 1, 0})
	raw.WriteString(name)
	if raw.Len()%2 == 1 {
		raw.WriteByte(0)
	}
	if raw.Len() > 255 {
		return nil, ErrNotSupported
	}
	content := raw.Bytes()
	content[0] = byte(len(content))
	copy(content[18:25], records[0].raw[18:25])
	content[28], content[31] = 1, 1
	content[recordNames] = byte(len(id))
	setBoth32(content[recordLength:], uint32(length))
	place := 2
	for place < len(records) && records[place].id < id {
		place++
	}
	return slices.Insert(records, place, record{raw: content, id: id, name: name}), nil
}

func packedLength(records []record) int64 {
	offset := 0
	for _, item := range records {
		if offset%sectorSize+len(item.raw) > sectorSize {
			offset = (offset/sectorSize + 1) * sectorSize
		}
		offset += len(item.raw)
	}
	return int64((offset + sectorSize - 1) / sectorSize * sectorSize)
}

func pack(target []byte, records []record) {
	offset := 0
	for _, item := range records {
		if offset%sectorSize+len(item.raw) > sectorSize {
			offset = (offset/sectorSize + 1) * sectorSize
		}
		offset += copy(target[offset:], item.raw)
	}
}

func setExtent(raw []byte, sector, length int64) {
	setBoth32(raw[recordExtent:], uint32(sector))
	setBoth32(raw[recordLength:], uint32(length))
}

func setBoth32(field []byte, value uint32) {
	binary.LittleEndian.PutUint32(field, value)
	binary.BigEndian.PutUint32(field[4:], value)
}

type overlay struct {
	source  io.ReaderAt
	size    int64
	patchAt int64
	patch   []byte
	tailAt  int64
	tail    []byte
}

func (o *overlay) ReadAt(p []byte, offset int64) (int, error) {
	read := 0
	for read < len(p) {
		at := offset + int64(read)
		rest := p[read:]
		switch {
		case at >= o.tailAt+int64(len(o.tail)):
			return read, io.EOF
		case at >= o.tailAt:
			read += copy(rest, o.tail[at-o.tailAt:])
		case at >= o.size:
			n := min(int64(len(rest)), o.tailAt-at)
			clear(rest[:n])
			read += int(n)
		case at >= o.patchAt && at < o.patchAt+int64(len(o.patch)):
			read += copy(rest, o.patch[at-o.patchAt:])
		default:
			end := o.size
			if at < o.patchAt {
				end = o.patchAt
			}
			n, err := o.source.ReadAt(rest[:min(int64(len(rest)), end-at)], at)
			read += n
			if err != nil && (err != io.EOF || n == 0) {
				return read, err
			}
		}
	}
	return read, nil
}
