package main

import (
	"nslookup/lib/common"
	"fmt"
)

func main() {
	a:="ton0vpNanEp5okOgNdjjBjZNhnX0SYqOV+fM1q+mizCmt/GtPLHKFzbf1E9QFPgKVgwIaH8zmwMxehtYqPz+Ixn/D8YLOb5bXrctJBZBQ2L3mYUuTZubdJRj2SURFK7eHIagJQwIXs6g/yNN8JEP6uagXsmB7qPxEMRhXaQHIPus9j5CGBJQ5GX+vZIu0e5WADQET0aGcRnI16mFGGlvnd7/uwJ0CxU+dnwBS0cKmuAxdo0QdArlrQxt2jH8JS8Gi4ZrM999AXjuhFJONbGoM00w3/JgJMN77VvaXg/wjdeM"
	info:=common.DecodeData(a)
	fmt.Println(string(info))
}
