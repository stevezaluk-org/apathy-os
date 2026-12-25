// MIT License
//
// Copyright (c) 2026 Steven A. Zaluk
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package rtnl

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/mdlayher/netlink"
)

// collectNlAttrFields Collects all fields of a struct with the `nlattr_type` struct tag set
func collectNlAttrFields(v any) map[uint16]reflect.StructField {
	reflected := reflect.TypeOf(v).Elem()

	fields := make(map[uint16]reflect.StructField, 0)
	for _, field := range reflect.VisibleFields(reflected) {
		if field.Tag.Get("nlattr_type") != "" {
			attrType, err := strconv.ParseUint(field.Tag.Get("nlattr_type"), 10, 16)
			if err != nil {
				continue // skip `nlattr_type` tags that are not integers
			}

			// safe cast down thanks to strconv.ParseUint
			fields[uint16(attrType)] = field
		}
	}

	return fields
}

// UnmarshalAttributes Unmarshals a netlink message into a struct containing `nlattr_type` struct tags
func UnmarshalAttributes(data []byte, v any, off int) error {
	decoder, err := netlink.NewAttributeDecoder(data[off:])
	if err != nil {
		return fmt.Errorf("rtnl/attribute: Failed to unmarshal attributes: %v", err)
	}

	fields := collectNlAttrFields(v)
	for decoder.Next() {
		field, ok := fields[decoder.Type()]
		if ok { // found an attribute tag to marshal
			value := reflect.ValueOf(v).Elem().FieldByName(field.Name)

			switch field.Type.Kind() {
			case reflect.Int8:
				value.SetInt(int64(decoder.Int8()))
			case reflect.Int16:
				value.SetInt(int64(decoder.Int16()))
			case reflect.Int32:
				value.SetInt(int64(decoder.Int32()))
			case reflect.Int64:
				value.SetInt(decoder.Int64())
			case reflect.Uint8:
				value.SetUint(uint64(decoder.Uint8()))
			case reflect.Uint16:
				value.SetUint(uint64(decoder.Uint16()))
			case reflect.Uint32:
				value.SetUint(uint64(decoder.Uint32()))
			case reflect.Uint64:
				value.SetUint(decoder.Uint64())
			case reflect.String:
				value.SetString(decoder.String())
			case reflect.Slice: // TODO: Only supports byte slices
				value.SetBytes(decoder.Bytes())
			}
		}
	}

	return nil
}

// MarshalAttributes Encodes the attributes provided in v into a byte slice and returns it
func MarshalAttributes(v any) ([]byte, error) {
	encoder := netlink.NewAttributeEncoder()
	fields := collectNlAttrFields(v)

	for typ, field := range fields {
		value := reflect.ValueOf(v).Elem().FieldByName(field.Name)

		switch field.Type.Kind() {
		case reflect.Int8:
			encoder.Int8(typ, int8(value.Int()))
		case reflect.Int16:
			encoder.Int16(typ, int16(value.Int()))
		case reflect.Int32:
			encoder.Int32(typ, int32(value.Int()))
		case reflect.Int64:
			encoder.Int64(typ, int64(value.Int()))
		case reflect.Uint8:
			encoder.Uint8(typ, uint8(value.Uint()))
		case reflect.Uint16:
			encoder.Uint16(typ, uint16(value.Uint()))
		case reflect.Uint32:
			encoder.Uint32(typ, uint32(value.Uint()))
		case reflect.Uint64:
			encoder.Uint64(typ, uint64(value.Uint()))
		case reflect.String:
			encoder.String(typ, value.String())
		case reflect.Slice: // TODO: Only supports byte slices
			if value.Len() == 0 {
				continue // Skip empty slices as this can screw up ordering
			}
			encoder.Bytes(typ, value.Bytes())
		}
	}

	ret, err := encoder.Encode()
	if err != nil {
		return nil, fmt.Errorf("rtnl/attribute: Failed to marshal attributes: %v", err)
	}

	return ret, nil
}
