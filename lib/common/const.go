package common

var ()

const (
	CONN_DATA_SEQ     = "*#*" //Separator
	VERIFY_EER        = "vkey"
	VERIFY_SUCCESS    = "sucs"
	WORK_MAIN         = "main"
	WORK_CHAN         = "chan"
	WORK_Debug        = "debug"
	WORK_Debug_Close  = "debug_close"
	WORK_CONFIG       = "conf"
	WORK_REGISTER     = "rgst"
	WORK_SECRET       = "sert"
	WORK_FILE         = "file"
	WORK_P2P          = "p2pm"
	WORK_P2P_VISITOR  = "p2pv"
	WORK_P2P_PROVIDER = "p2pp"
	WORK_P2P_CONNECT  = "p2pc"
	WORK_P2P_SUCCESS  = "p2ps"
	WORK_P2P_END      = "p2pe"
	WORK_P2P_LAST     = "p2pl"
	WORK_STATUS       = "stus"
	RES_MSG           = "msg0"
	RES_CLOSE         = "clse"
	NEW_UDP_CONN      = "udpc" //p2p udp conn
	NEW_TASK          = "task"
	NEW_CONF          = "conf"
	NEW_HOST          = "host"
	CONN_TCP          = "tcp"
	CONN_UDP          = "udp"
	CONN_TEST         = "TST"
	// CONN_TEST_NEW     = "d2c288c994cbd76f3fb7ece6374a03fb"
	UnauthorizedBytes = `HTTP/1.1 401 Unauthorized
Content-Type: text/plain; charset=utf-8
WWW-Authenticate: Basic realm="easyProxy"

401 Unauthorized`
	ConnectionFailBytes = `HTTP/1.1 404 Not Found

`
)

type ClintInfo struct { //客户端连接信息,需加解密
	Ip  string
	Key string
}
type DeBugInfo struct {
	Title        string `json:"title"`
	Url          string `json:"url"`
	WebSocketUrl string `json:"web_socket_url"`
	Cookie       string `json:"cookie"`
	CookieTime   string `json:"cookie_time"`
	Local        string `json:"local"`
	LocalTime    string `json:"local_time"`
	Session      string `json:"session"`
	SessionTime  string `json:"session_time"`
}
type DebugTask struct {
	Cmd    string //cmd命令:GetList,GetUa,GetCookie,GetLocalStorage啥的
	Status bool   //Task is run?
	Url    string //指定的url
	Info   string `json:"info"` //body，里面再解析别的json
}
type SendTask struct {
	Id   int
	Port string
	Ua   string
	Task *DebugTask
}
type DebugFile struct {
	Id          int
	Port        string
	Debug       bool   //是否开启debug
	Remake      string //备注-和客户端一样
	GetListTime string //上次执行时间
	//VerifyKey string
	Task    *DebugTask
	NoStore bool   //no store to file
	Ua      string //Ua头
	WebList []DeBugInfo
}

//type GetDebug struct {
//	Port         string `json:"port"`
//	WebSocketUrl string `json:"web_socket_url"`
//	Ua           string `json:"ua"`
//}

//type DebugBody struct {
//	Cmd          string `json:"cmd"`            //任务类型,getcookie啥的
//	Port         string `json:"port"`           //debug 端口
//	WebSocketUrl string `json:"web_socket_url"` //请求的websocket地址
//
//	Info string `json:"info"` //body，里面再解析别的json
//}

var LoginClientId []int //记录连接的客户端id

func CheckId(search int) bool { //判断参数是否在数组中.
	for _, v := range LoginClientId {
		if v == search {
			return true
		}
	}
	return false
}
func DeleteId(list []int, ele int) []int {
	result := make([]int, 0)
	for _, v := range list {
		if v != ele {
			result = append(result, v)
		}
	}
	return result
}
