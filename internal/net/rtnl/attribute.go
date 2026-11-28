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
	for i := range reflected.NumField() {
		field := reflected.Field(i)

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
func UnmarshalAttributes(msg netlink.Message, v any, off int) error {
	decoder, err := netlink.NewAttributeDecoder(msg.Data[off:])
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
