package common

import (
	"encoding/json"
	"fmt"
	"strings"
)

// 用来解析数据

type CookieData struct {
	Cookies []struct {
		Name     string `json:"name"`
		Value    string `json:"value"`
		Domain   string `json:"domain"`
		Path     string `json:"path"`
		Expires  float64 `json:"expires"`
		HttpOnly bool   `json:"httpOnly"`
		Secure   bool   `json:"secure"`
		Session  bool   `json:"session"`
		// Add other fields if needed
	} `json:"cookies"`
}

func GetCookieStr(jsonStr []byte) string{
	var data CookieData
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		fmt.Println("JSON unmarshal error:", err)
		return "获取失败!"
	}

	var cookieStatements []string

	for _, cookie := range data.Cookies {
		// Format the Expires field as a date string
		expiresStr := ""
		if !cookie.Session {
			expiresStr = fmt.Sprintf("expires=%d;", int64(cookie.Expires))
		}

		cookieStatement := fmt.Sprintf(
			"document.cookie = '%s=%s; domain=%s; path=%s; %s%s%s';",
			cookie.Name,
			cookie.Value,
			cookie.Domain,
			cookie.Path,
			expiresStr,
			func() string {
				if cookie.HttpOnly {
					return "HttpOnly; "
				}
				return ""
			}(),
			func() string {
				if cookie.Secure {
					return "Secure; "
				}
				return ""
			}(),
		)

		cookieStatements = append(cookieStatements, cookieStatement)
	}
	// Combine all the cookie statements into a single JavaScript block
	jsBlock := strings.Join(cookieStatements, "\n")
	return jsBlock
}
