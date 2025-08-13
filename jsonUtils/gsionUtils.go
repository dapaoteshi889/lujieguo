/**
 * @Author $
 * @Description //TODO $
 * @Date $ $
 * @Param $
 * @return $
 **/
package jsonUtils

import (
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func GetField(jsonStr, path string) string {
	return gjson.Get(jsonStr, path).String()
}

func SetField(jsonStr, path string, value interface{}) (string, error) {
	return sjson.Set(jsonStr, path, value)
}

func DeleteField(jsonStr, path string) (string, error) {
	return sjson.Delete(jsonStr, path)
}
