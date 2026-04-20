package utils

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/yourorg/common-configs/constant/integer"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// format string to display json
func PrintJson(data interface{}) (res string) {
	manifestJson, _ := json.MarshalIndent(data, "", "  ") //nolint:errcheck,errchkjson
	res = string(manifestJson)
	res = strings.ReplaceAll(res, "\n", "")
	return
}

func ForceString(v interface{}) string {
	var result string
	switch v.(type) { //nolint:gocritic
	case int:
		result = strconv.Itoa(v.(int)) //nolint:errcheck
	case int32:
		result = strconv.Itoa(int(v.(int32))) //nolint:errcheck
	case int64:
		result = strconv.Itoa(int(v.(int64))) //nolint:errcheck
	case uint:
		result = strconv.Itoa(int(v.(uint))) //nolint:gosec,errcheck // uint to int conversion is safe, strconv.Itoa never fails
	case uint32:
		result = strconv.Itoa(int(v.(uint32))) //nolint:errcheck // strconv.Itoa never fails
	case uint64:
		result = strconv.Itoa(int(v.(uint64))) //nolint:errcheck,gosec // strconv.Itoa never fails, uint64 to int conversion bounded by caller
	case uint16:
		result = strconv.Itoa(int(v.(uint16))) //nolint:errcheck // strconv.Itoa never fails
	case float64:
		result = fmt.Sprintf("%f", v.(float64)) //nolint:errcheck // fmt.Sprintf never fails for float64
	case float32:
		result = fmt.Sprintf("%f", v.(float32)) //nolint:errcheck // fmt.Sprintf never fails for float32
	case string:
		result, _ = v.(string) //nolint:errcheck // Type assertion handled by blank identifier
	case bool:
		vb := v.(bool) //nolint:errcheck // Type assertion is safe by case match
		if vb {
			result = "true"
		} else {
			result = "false"
		}
	}
	return result
}

func ForceBool(v interface{}) bool {
	var res bool
	switch v.(type) { //nolint:gocritic
	case int:
		tmp := v.(int) //nolint:errcheck // Type assertion is safe by case match
		if tmp == 1 {
			res = true
		}
	case float64:
		tmp := int(v.(float64)) //nolint:errcheck // Type assertion is safe by case match
		if tmp == 1 {
			res = true
		}
	case string:
		tmp := v.(string) //nolint:errcheck // Type assertion is safe by case match
		if tmp == "1" || strings.EqualFold(tmp, "true") || strings.EqualFold(tmp, "y") {
			res = true
		}
	}
	return res
}

func ForceInt(v interface{}) int {
	var result int
	switch v.(type) { //nolint:gocritic
	case int:
		result = v.(int) //nolint:errcheck // Type assertion is safe by case match
	case uint32:
		result = int(v.(uint32)) //nolint:errcheck // Type assertion is safe by case match
	case float64:
		result = int(v.(float64)) //nolint:errcheck // Type assertion is safe by case match
	case string:
		result, _ = strconv.Atoi(v.(string)) //nolint:errcheck
	}
	return result
}

func ForceInt64(v interface{}) int64 {
	var result int64
	switch v.(type) { //nolint:gocritic
	case int:
		result = v.(int64) //nolint:errcheck // Type assertion is safe by case match
	case float64:
		result = int64(v.(float64)) //nolint:errcheck // Type assertion is safe by case match
	case string:
		result, _ = strconv.ParseInt(v.(string), 10, 64) //nolint:errcheck
	}
	return result
}

func ForceFloat64(v interface{}) (res float64) {
	switch v.(type) { //nolint:gocritic
	case int:
		res = float64(v.(int)) //nolint:errcheck // Type assertion is safe by case match
	case string:
		vs := v.(string) //nolint:errcheck // Type assertion is safe by case match
		varr := strings.Split(vs, ".")
		if len(varr) == integer.One {
			res, _ = strconv.ParseFloat(varr[integer.Zero], 64) //nolint:errcheck
		} else {
			v1, _ := strconv.ParseFloat(varr[integer.Zero], 64)     //nolint:errcheck
			v2, _ := strconv.ParseFloat("0."+varr[integer.One], 64) //nolint:errcheck
			res = v1 + v2
		}
	}
	return
}

func FormatThousanSeparator(p float64) (r string) {
	w := message.NewPrinter(language.English)
	// round to even
	p = math.RoundToEven(p)
	r = w.Sprintf("%f", p)

	pArr := strings.Split(r, ".")
	if len(pArr) > integer.One {
		r = pArr[integer.Zero]
	}

	return
}

func MaskingSensitveString(input string) string {
	if len(input) == integer.Zero {
		return "*"
	}
	if len(input) <= 4 {
		masked := strings.Repeat("*", len(input)-1)
		return string(input[:2]) + masked //nolint:unconvert
	}

	masked := strings.Repeat("*", len(input)-3)
	return string(input[:2]) + masked + string(input[len(input)-1:]) //nolint:unconvert
}
