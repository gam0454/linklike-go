package gamedata

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Column type codes used by the masterdata binary format.
const (
	colString = 16
	colVarint = 32
	colInt8   = 48
	colInt16  = 49
	colInt32  = 50
	colInt64  = 51
)

const masterTimeLayout = "2006-01-02 15:04:05"

var timeType = reflect.TypeOf(time.Time{})

// readVarint64 decodes an unsigned LEB128-style varint (max 10 bytes).
func readVarint64(r io.ByteReader) (int64, error) {
	var value uint64
	var shift uint
	for i := 0; i < 10; i++ {
		b, err := r.ReadByte()
		if err != nil {
			if err == io.EOF {
				return 0, errors.New("stream ended prematurely while decoding varint")
			}
			return 0, err
		}
		if b&0x80 == 0 {
			return int64(value | uint64(b)<<shift), nil
		}
		value |= uint64(b&0x7f) << shift
		shift += 7
	}
	return 0, errors.New("variable length integer is too large")
}

func readInt32(r io.Reader) (int32, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, err
	}
	return int32(binary.BigEndian.Uint32(b[:])), nil
}

// readCString reads a NUL-terminated UTF-8 string. Like the Java version it
// silently accepts EOF as a terminator.
func readCString(r *bufio.Reader) (string, error) {
	b, err := r.ReadBytes(0)
	if err != nil {
		if err == io.EOF {
			return string(b), nil
		}
		return "", err
	}
	return string(b[:len(b)-1]), nil
}

// LoadMaster reads dir/label (a masterdata binary table) into a slice of T.
//
// Format (all multi-byte integers big-endian unless noted):
//
//	magic 0xDA 0x00, 2 skipped bytes, varint rows, varint cols,
//	per column: int32 (ignored) + int32 type code,
//	then column-major data: for each column, for each row, one cell.
//
// Columns are assigned to T's fields strictly by declaration order. Fields
// tagged `master:"-"` are skipped. Extra columns beyond the struct's fields
// are ignored, exactly like the Java reflection loader.
func LoadMaster[T any](dir, label string) ([]T, error) {
	rows, err := loadMaster[T](dir, label)
	if err != nil {
		return nil, fmt.Errorf("failed to process master data file %s: %w", label, err)
	}
	log.Printf("[%s] Successfully loaded %d rows.", label, len(rows))
	return rows, nil
}

func loadMaster[T any](dir, label string) ([]T, error) {
	var zero T
	t := reflect.TypeOf(zero)
	if t == nil || t.Kind() != reflect.Struct {
		return nil, errors.New("target type must be a struct")
	}

	f, err := os.Open(filepath.Join(dir, label))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)

	var magic [2]byte
	if _, err := io.ReadFull(r, magic[:]); err != nil {
		return nil, err
	}
	if magic[0] != 0xDA || magic[1] != 0x00 {
		return nil, errors.New("invalid file format signature")
	}
	if _, err := r.Discard(2); err != nil {
		return nil, err
	}

	totalRows, err := readVarint64(r)
	if err != nil {
		return nil, err
	}
	totalCols, err := readVarint64(r)
	if err != nil {
		return nil, err
	}
	if totalRows <= 0 {
		return []T{}, nil
	}
	if totalRows > 50_000_000 || totalCols < 0 || totalCols > 100_000 {
		return nil, fmt.Errorf("implausible table size: %d rows x %d cols", totalRows, totalCols)
	}

	colTypes := make([]int32, totalCols)
	for c := range colTypes {
		if _, err := readInt32(r); err != nil { // UpdateTableFromBinary (unused)
			return nil, err
		}
		if colTypes[c], err = readInt32(r); err != nil {
			return nil, err
		}
	}

	// Field indexes in declaration order, skipping `master:"-"`.
	var fields []int
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Tag.Get("master") == "-" {
			continue
		}
		fields = append(fields, i)
	}

	rows := make([]T, totalRows)
	for col := 0; col < int(totalCols); col++ {
		if col >= len(fields) {
			break
		}
		fi := fields[col]
		for row := range rows {
			fv := reflect.ValueOf(&rows[row]).Elem().Field(fi)
			if err := readCell(r, colTypes[col], fv); err != nil {
				return nil, fmt.Errorf("column %d (%s), row %d: %w", col, t.Field(fi).Name, row, err)
			}
		}
	}
	return rows, nil
}

func readCell(r *bufio.Reader, colType int32, fv reflect.Value) error {
	switch colType {
	case colString:
		s, err := readCString(r)
		if err != nil {
			return err
		}
		return assignString(fv, s)
	case colVarint:
		v, err := readVarint64(r)
		if err != nil {
			return err
		}
		return assignNumber(fv, v)
	case colInt8:
		b, err := r.ReadByte()
		if err != nil {
			return err
		}
		return assignNumber(fv, int64(int8(b)))
	case colInt16:
		var b [2]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return err
		}
		return assignNumber(fv, int64(int16(binary.BigEndian.Uint16(b[:]))))
	case colInt32:
		v, err := readInt32(r)
		if err != nil {
			return err
		}
		return assignNumber(fv, int64(v))
	case colInt64:
		var b [8]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return err
		}
		return assignNumber(fv, int64(binary.BigEndian.Uint64(b[:])))
	default:
		return fmt.Errorf("unknown binary data type code: %d", colType)
	}
}

// assignNumber stores v into an integer-kinded field. Java `int` fields are 32
// bit, so values are truncated the same way (int)value did in Java. Named int
// types that implement Valid() (the master enums) are range-checked.
func assignNumber(fv reflect.Value, v int64) error {
	switch fv.Kind() {
	case reflect.Int, reflect.Int32:
		fv.SetInt(int64(int32(v)))
	case reflect.Int16:
		fv.SetInt(int64(int16(v)))
	case reflect.Int8:
		fv.SetInt(int64(int8(v)))
	case reflect.Int64:
		fv.SetInt(v)
	default:
		return fmt.Errorf("cannot assign numeric value to field of type %s", fv.Type())
	}
	if e, ok := fv.Interface().(interface{ Valid() bool }); ok && !e.Valid() {
		return fmt.Errorf("code %d not found in %s", fv.Int(), fv.Type().Name())
	}
	return nil
}

// assignString handles string, time.Time ("yyyy-MM-dd HH:mm:ss", UTC) and
// []int (comma separated) fields. Any other target type is ignored silently,
// matching the Java loader.
func assignString(fv reflect.Value, s string) error {
	switch {
	case fv.Kind() == reflect.String:
		fv.SetString(s)
	case fv.Type() == timeType:
		if s == "" {
			// Java would throw DateTimeParseException here and abort the
			// whole file; a zero time is friendlier for optional columns.
			fv.Set(reflect.ValueOf(time.Time{}))
			return nil
		}
		t, err := time.Parse(masterTimeLayout, s)
		if err != nil {
			return err
		}
		fv.Set(reflect.ValueOf(t))
	case fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.Int:
		list, err := parseIntList(s)
		if err != nil {
			return err
		}
		fv.Set(reflect.ValueOf(list))
	}
	return nil
}

func parseIntList(s string) ([]int, error) {
	if s == "" {
		return []int{}, nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
