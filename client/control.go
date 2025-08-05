package client

import (
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/astaxie/beego/logs"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xtaci/kcp-go"
	"golang.org/x/net/proxy"
	"nslookup/lib/common"
	"nslookup/lib/config"
	"nslookup/lib/conn"
	"nslookup/lib/crypt"
	"nslookup/lib/version"
)

func GetTaskStatus(path string) {
	cnf, err := config.NewConfig(path, []byte{})
	if err != nil {
		log.Fatalln(err)
	}
	c, err := NewConn(cnf.CommonConfig.Tp, cnf.CommonConfig.VKey, cnf.CommonConfig.Server, common.WORK_CONFIG, cnf.CommonConfig.ProxyUrl)
	if err != nil {
		log.Fatalln(err)
	}
	if _, err := c.Write([]byte(common.WORK_STATUS)); err != nil {
		log.Fatalln(err)
	}
	//read now vKey and write to server
	if f, err := common.ReadAllFromFile(filepath.Join(common.GetTmpPath(), "npc_vkey.txt")); err != nil {
		log.Fatalln(err)
	} else if _, err := c.Write([]byte(crypt.Md5(string(f)))); err != nil {
		log.Fatalln(err)
	}
	var isPub bool
	binary.Read(c, binary.LittleEndian, &isPub)
	if l, err := c.GetLen(); err != nil {
		log.Fatalln(err)
	} else if b, err := c.GetShortContent(l); err != nil {
		log.Fatalln(err)
	} else {
		arr := strings.Split(string(b), common.CONN_DATA_SEQ)
		for _, v := range cnf.Hosts {
			if common.InStrArr(arr, v.Remark) {
				log.Println(v.Remark, "ok")
			} else {
				log.Println(v.Remark, "not running")
			}
		}
		for _, v := range cnf.Tasks {
			ports := common.GetPorts(v.Ports)
			if v.Mode == "secret" {
				ports = append(ports, 0)
			}
			for _, vv := range ports {
				var remark string
				if len(ports) > 1 {
					remark = v.Remark + "_" + strconv.Itoa(vv)
				} else {
					remark = v.Remark
				}
				if common.InStrArr(arr, remark) {
					log.Println(remark, "ok")
				} else {
					log.Println(remark, "not running")
				}
			}
		}
	}
	os.Exit(0)
}

var errAdd = errors.New("The server returned an error, which port or host may have been occupied or not allowed to open.")

// Create a new connection with the server and verify it

/*
传入的是bridgeConnType、vKey、server、一个常量main、porxyUrl
*/
func NewConn(tp string, vkey string, server string, connType string, proxyUrl string) (*conn.Conn, error) {
	var err error
	var connection net.Conn
	var sess *kcp.UDPSession
	if tp == "tcp" {
		if proxyUrl != "" {
			u, er := url.Parse(proxyUrl)
			if er != nil {
				return nil, er
			}
			switch u.Scheme {
			case "socks5":
				n, er := proxy.FromURL(u, nil)
				if er != nil {
					return nil, er
				}
				connection, err = n.Dial("tcp", server)

			}
		} else {
			connection, err = net.Dial("tcp", server)
		}
	} else {
		sess, err = kcp.DialWithOptions(server, nil, 10, 3)
		if err == nil {
			conn.SetUdpSession(sess)
			connection = sess
		}
	}
	if err != nil {
		return nil, err
	}
	connection.SetDeadline(time.Now().Add(time.Second * 10))
	defer connection.SetDeadline(time.Time{})
	c := conn.NewConn(connection)
	/*
		写入TST
	*/
	// if _, err := c.Write([]byte(common.CONN_TEST)); err != nil {
	if _, err := c.Write([]byte(config.RandomKeyClient)); err != nil {
		return nil, err
	}
	/*
		第一次写入当前版本, 这里进行魔改，把salt+version的md5进行发送，然后服务端直接进行校验，

		之后还支持用自定义的salt来进行，还支持在flag中进行配置
	*/
	/*
	 */
	// b, err2 := c.GetShortLenContent()
	b, err2 := c.GetShortLenContent()
	if err2 != nil {
		return nil, err2
	}
	// fmt.Printf("b: %v\n", b)
	orige, err3 := version.Aes_Decode(string(b), []byte(config.RandomKeyClient[0:16]))
	// fmt.Printf("orige: %v\n", orige)
	// fmt.Printf("orige: %v\n", orige)
	if err3 != nil {
		return nil, err3
	}
	Server_Random := orige[32:40] //拿到服务端的随机数
	config.Server_Random = string(Server_Random)
	// fmt.Printf("b3: %v\n", Server_Random)
	Version_MD5 := string(orige[0:32])
	// fmt.Printf("Version_MD5: %v\n", Version_MD5)
	if crypt.Md5(version.GetVersion()) != Version_MD5 {
		logs.Error("The client does not match the server version. The current core version of the client is", version.GetVersion())
		return nil, err
	}
	// fmt.Printf("string(b3): %v\n", string(Server_Random))
	As_Req2 := crypt.Md5(version.GetVersion() + string(Server_Random))
	// fmt.Printf("As_Req2: %v\n", As_Req2)
	err4 := c.WriteLenContent([]byte(As_Req2))
	if err4 != nil {
		return nil, err4
	}
	// if err := c.WriteLenContent([]byte(version.GetVersion())); err != nil {
	// 	// if err := c.WriteLenContent([]byte(version.Base_md5(""))); err != nil {
	// 	return nil, err
	// }
	/*
		再次写入当前版本
	*/

	/*
		获取md5
	*/
	// b, err := c.GetShortContent(32)
	// if err != nil {
	// 	logs.Error(err)
	// 	return nil, err
	// }
	/*
		进行md5的校验
	*/
	// if crypt.Md5(version.GetVersion()) != string(b) {
	// 	logs.Error("The client does not match the server version. The current core version of the client is", version.GetVersion())
	// 	return nil, err
	// }
	/*
		这里在写入md5加密的vkey
	*/
	// fmt.Printf("version Client_Random %v\n", config.RandomKeyClient)
	// fmt.Printf("version.Server_Random: %v\n", Server_Random)

	Sum_RandomKey := config.RandomKeyClient + string(Server_Random)
	New_RandomKey := crypt.Md5(Sum_RandomKey)
	if vkey != "" {
		NewData, err5 := version.Aes_Encode(vkey, []byte(New_RandomKey[0:16]))
		if err5 != nil {
			return nil, err5
		}
		 //fmt.Printf("New_RandomKey: %v\n", New_RandomKey)
		// fmt.Printf("NewData: %v\n", NewData)
		err6 := c.WriteLenContent(NewData)
		if err6 != nil {
			return nil, err6
		}
	} else {
		_, err5 := c.Write([]byte(""))
		if err5 != nil {
			return nil, err5
		}
	}
	// if _, err := c.Write([]byte(common.Getverifyval(vkey))); err != nil {
	// 	return nil, err
	// }
	/*
		读取标志不是vkey，就说明验证成功
	*/
	b2, err5 := c.GetShortLenContent()
	if err5 != nil {
		return nil, err5
	} else if string(b2) == string(Server_Random) {
		return nil, errors.New(fmt.Sprintf("Validation key %s incorrect", vkey))
	}
	// if s, err := c.ReadFlag(); err != nil {
	// 	return nil, err
	// } else if s == common.VERIFY_EER {
	// 	return nil, errors.New(fmt.Sprintf("Validation key %s incorrect", vkey))
	// }
	/*
		把默认的main写入到流量中去
	*/
	//fmt.Println("string(b2):",string(b2))
	NewData, err6 := version.Aes_Encode(connType, []byte(New_RandomKey))
	if err6 != nil {
		return nil, err6
	}
	//fmt.Println("NewData:",string(NewData))
	err7 := c.WriteLenContent(NewData)
	if err7 != nil {
		return nil, err7
	}

	// if _, err := c.Write([]byte(connType)); err != nil {
	// 	return nil, err
	// }
	c.SetAlive(tp)

	return c, nil
}

func getNextAddr(addr string, n int) (string, error) {
	arr := strings.Split(addr, ":")
	if len(arr) != 2 {
		return "", errors.New(fmt.Sprintf("the format of %s incorrect", addr))
	}
	if p, err := strconv.Atoi(arr[1]); err != nil {
		return "", err
	} else {
		return arr[0] + ":" + strconv.Itoa(p+n), nil
	}
}
