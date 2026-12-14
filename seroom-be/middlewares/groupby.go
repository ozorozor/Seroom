package middleware

import (
	"fmt"
	"reflect"
)

// GroupBy mengelompokkan slice struct berdasarkan nama field.
// Contoh: hasil, _ := middleware.GroupBy("Gedung", daftarRuang)
func GroupBy[T any](key string, data []T) (map[string][]T, error) {
	result := make(map[string][]T)
	for _, item := range data {
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}
		fieldVal := v.FieldByName(key)
		if !fieldVal.IsValid() {
			return nil, fmt.Errorf("field %s tidak ada di struct", key)
		}
		groupKey := fmt.Sprintf("%v", fieldVal.Interface())
		result[groupKey] = append(result[groupKey], item)
	}
	return result, nil
}

// GroupByMap mengelompokkan slice map berdasarkan key.
// Data tanpa key tersebut masuk ke grup "".
func GroupByMap(key string, data []map[string]interface{}) map[string][]map[string]interface{} {
	result := make(map[string][]map[string]interface{})
	for _, val := range data {
		groupKey := ""
		if v, ok := val[key]; ok {
			groupKey = fmt.Sprintf("%v", v)
		}
		result[groupKey] = append(result[groupKey], val)
	}
	return result
}
