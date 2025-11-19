package utils

import (
	"fmt"
	"time"
)

func ConvertString(timeLayout string, data interface{}) string {
	switch data.(type) {
	case nil:
		return "" // here v has type interface{}
	case int:
		return fmt.Sprintf("%d", data.(int))
	case int8:
		return fmt.Sprintf("%d", data.(int8))
	case int16:
		return fmt.Sprintf("%d", data.(int16))
	case int32:
		return fmt.Sprintf("%d", data.(int32))
	case int64:
		return fmt.Sprintf("%d", data.(int64))
	case uint:
		return fmt.Sprintf("%d", data.(uint))
	case uint8:
		return fmt.Sprintf("%d", data.(uint8))
	case uint16:
		return fmt.Sprintf("%d", data.(uint16))
	case uint32:
		return fmt.Sprintf("%d", data.(uint32))
	case uint64:
		return fmt.Sprintf("%d", data.(uint64))
	case float32:
		return fmt.Sprintf("%f", data.(float32))
	case float64:
		return fmt.Sprintf("%f", data.(float64))
	case bool:
		return fmt.Sprintf("%t", data.(bool))
	case string:
		return data.(string)
	case []byte:
		return string(data.([]byte))
	case time.Time:
		return data.(time.Time).Format(timeLayout)
	default:
		return fmt.Sprintf("%v", data)
	}

}

func ArrayInterfaceToString(values []interface{}) []string {

	typeValues := make([]string, len(values))

	for i, _ := range values {

		typeValues[i] = InterfaceToString(values[i])
	}

	return typeValues
}

// IsEmpty returns if the object is considered as empty or not.
func IsEmpty(obj interface{}) bool {
	if obj == nil || obj == "" || obj == false {
		return true
	}

	return false
}
