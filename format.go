package tool

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"unsafe"
)

// FormatInt
// interface{} 转换为整形
func FormatInt(data interface{}) (int, error) {
	switch v := data.(type) {
	case json.Number:
		i, err := v.Int64()
		return int(i), err
	case float32, float64:
		return int(reflect.ValueOf(v).Float()), nil
	case int, int8, int16, int32, int64:
		return int(reflect.ValueOf(v).Int()), nil
	case uint, uint8, uint16, uint32, uint64:
		return int(reflect.ValueOf(v).Uint()), nil
	case string:
		return strconv.Atoi(v)
	}
	return 0, errors.New("invalid value type")
}

// FormatInt64
// 转换成int64
func FormatInt64(data interface{}) (int64, error) {
	switch v := data.(type) {
	case json.Number:
		return v.Int64()
	case float32, float64:
		return int64(reflect.ValueOf(v).Float()), nil
	case int, int8, int16, int32, int64:
		return reflect.ValueOf(v).Int(), nil
	case uint, uint8, uint16, uint32, uint64:
		return int64(reflect.ValueOf(v).Uint()), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	}
	return 0, errors.New("invalid value type")
}

// FormatFloat
// interface{} 转换为浮点
func FormatFloat(data interface{}) (float64, error) {
	switch v := data.(type) {
	case json.Number:
		return v.Float64()
	case float32, float64:
		return reflect.ValueOf(v).Float(), nil
	case int, int8, int16, int32, int64:
		return float64(reflect.ValueOf(v).Int()), nil
	case uint, uint8, uint16, uint32, uint64:
		return float64(reflect.ValueOf(v).Uint()), nil
	case string:
		return strconv.ParseFloat(v, 64)
	}
	return 0, errors.New("invalid value type")
}

// FormatString
// interface{} 转换为字符串
func FormatString(data interface{}) (string, error) {
	switch v := data.(type) {
	case json.Number:
		i, err := v.Int64()
		if err != nil {
			return "", err
		}
		return strconv.FormatInt(i, 10), nil
	case float32, float64:
		fdata := reflect.ValueOf(v).Float()
		return strconv.FormatFloat(fdata, 'f', -1, 64), nil
	case int, int8, int16, int32, int64:
		idata := reflect.ValueOf(v).Int()
		return strconv.FormatInt(idata, 10), nil
	case uint, uint8, uint16, uint32, uint64:
		udata := reflect.ValueOf(v).Uint()
		return strconv.FormatUint(udata, 10), nil
	case string:
		return v, nil
	}
	return "", errors.New("invalid value type")
}

// FormatMapStringString
// 转换为map类型其中key,value都是字符类型的
func FormatMapStringString(data interface{}) (map[string]string, error) {
	if mapData, ok := data.(map[string]string); ok {
		return mapData, nil
	} else {
		return nil, errors.New("invalid map type")
	}
}

// FormatMapString
// 转换为map，key为字符串类型
func FormatMapString(data interface{}) (map[string]interface{}, error) {
	if mapData, ok := data.(map[string]interface{}); ok {
		return mapData, nil
	} else {
		return nil, errors.New("invalid map type")
	}
}

// FormatArrayString
// 转成字符串数组
func FormatArrayString(data interface{}) ([]string, error) {
	if arrData, ok := data.([]string); ok {
		return arrData, nil
	} else {
		return nil, errors.New("invalid map type")
	}
}

// FormatArrayInterface
// 转成字符串数组
func FormatArrayInterface(data interface{}) ([]interface{}, error) {
	if arrData, ok := data.([]interface{}); ok {
		return arrData, nil
	} else {
		return nil, errors.New("invalid map type")
	}
}

// FormatArrayMap
// 转换为map的数组
func FormatArrayMap(data interface{}) ([]map[string]interface{}, error) {
	var tmp []interface{}
	var tmpMap []map[string]interface{}

	var ok = false
	if tmpMap, ok = data.([]map[string]interface{}); ok {
		return tmpMap, nil
	}

	if tmp, ok = data.([]interface{}); ok {
		list := []map[string]interface{}{}
		for _, valIf := range tmp {
			var valMap map[string]interface{}
			if valMap, ok = valIf.(map[string]interface{}); !ok {
				return nil, errors.New("invalid array map type")
			}
			list = append(list, valMap)
		}
		return list, nil
	}

	return nil, errors.New("invalid array map type")
}

// StringToBytes
// string不被编辑的场景可以使用
// 谨慎 提升性能同时存在安全隐患
func StringToBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// BytesToString
func BytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}
