// Package env содержит помощники для чтения переменных окружения.
package env

import (
	"os"
	"strconv"
	"strings"
)

// String возвращает значение переменной или def, если она не задана или пуста.
func String(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// Int возвращает целое значение переменной или def при пустом/некорректном значении.
func Int(key string, def int) int {
	v := String(key, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

// Bool возвращает булево значение переменной или def при пустом/некорректном значении.
func Bool(key string, def bool) bool {
	v := String(key, "")
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// List разбирает список значений через запятую, пропуская пустые элементы.
func List(key string) []string {
	var out []string
	for _, p := range strings.Split(String(key, ""), ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
