/**
 * @Author $
 * @Description //TODO $
 * @Date $ $
 * @Param $
 * @return $
 **/
package jsonUtils

import (
	"encoding/json"
	"errors"
)

func JsonToMap(jsonStr string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &result)
	return result, err
}

// 支持多层嵌套
func GetNestedField(m map[string]interface{}, keys ...string) (interface{}, error) {
	var cur interface{} = m
	for _, k := range keys {
		m1, ok := cur.(map[string]interface{})
		if !ok {
			return nil, errors.New("not a map at layer " + k)
		}
		cur, ok = m1[k]
		if !ok {
			return nil, errors.New("key not found: " + k)
		}
	}
	return cur, nil
}

// 修改（写入）任意字段 支持多层嵌套
func SetNestedField(m map[string]interface{}, value interface{}, keys ...string) error {
	if len(keys) == 0 {
		return errors.New("no keys")
	}
	cur := m
	for _, k := range keys[:len(keys)-1] {
		if next, ok := cur[k].(map[string]interface{}); ok {
			cur = next
		} else {
			// 如果中间层不存在就新建
			next := make(map[string]interface{})
			cur[k] = next
			cur = next
		}
	}
	cur[keys[len(keys)-1]] = value
	return nil
}

func MapToJson(m map[string]interface{}) (string, error) {
	b, err := json.Marshal(m)
	return string(b), err
}
