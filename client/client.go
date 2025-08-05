package client

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/astaxie/beego/logs"
	//"github.com/astaxie/beego/logs"

	//"github.com/astaxie/beego/logs"

	//"github.com/astaxie/beego/logs"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	nps_mux "ehang.io/nps-mux"

	//"github.com/astaxie/beego/logs"
	"github.com/xtaci/kcp-go"

	"nslookup/lib/common"
	"nslookup/lib/config"
	"nslookup/lib/conn"
	"nslookup/lib/crypt"
)

type TRPClient struct {
	svrAddr        string
	bridgeConnType string
	proxyUrl       string
	vKey           string
	p2pAddr        map[string]string
	tunnel         *nps_mux.Mux
	signal         *conn.Conn
	ticker         *time.Ticker
	cnf            *config.Config
	disconnectTime int
	once           sync.Once
}

//new client

/*
bridgeConnType传入的是Tcp
*/
func NewRPClient(svraddr string, vKey string, bridgeConnType string, proxyUrl string, cnf *config.Config, disconnectTime int) *TRPClient {
	//fmt.Println("cnf:", cnf)
	return &TRPClient{
		svrAddr:        svraddr,
		p2pAddr:        make(map[string]string, 0),
		vKey:           vKey,
		bridgeConnType: bridgeConnType,
		proxyUrl:       proxyUrl,
		cnf:            cnf,
		disconnectTime: disconnectTime,
		once:           sync.Once{},
	}
}

var NowStatus int
var CloseClient bool

// start
func (s *TRPClient) Start() {
	CloseClient = false
retry:
	if CloseClient {
		return
	}
	NowStatus = 0
	/*
		传入的是bridgeConnType、vKey、server、一个常量main、porxyUrl
	*/
	c, err := NewConn(s.bridgeConnType, s.vKey, s.svrAddr, common.WORK_MAIN, s.proxyUrl)
	if err != nil {
		logs.Error("The connection server failed and will be reconnected in five seconds, error", err.Error())
		time.Sleep(time.Second * 5)
		goto retry
	}
	if c == nil {
		logs.Error("Error data from server, and will be reconnected in five seconds")
		time.Sleep(time.Second * 5)
		goto retry
	}
	//fmt.Println("s:",s)
	logs.Info("Successful connection with server %s", s.svrAddr)
	//monitor the connection
	go s.ping()
	s.signal = c
	//start a channel connection
	go s.newChan()
	go s.newDebug()
	//start health check if the it's open
	//go heathCheck(s.cnf.Healths, s.signal)
	//if s.cnf != nil && len(s.cnf.Healths) > 0 {
	//	go heathCheck(s.cnf.Healths, s.signal)
	//}
	NowStatus = 1
	//msg connection, eg udp
	s.handleMain()
}

// handle main connection
func (s *TRPClient) handleMain() {
	for {
		flags, err := s.signal.ReadFlag()
		if err != nil {
			logs.Error("Accept server data error %s, end this service", err.Error())
			break
		}
		fmt.Println("flags:", flags)
		switch flags {
		case common.NEW_UDP_CONN:
			//read server udp addr and password
			if lAddr, err := s.signal.GetShortLenContent(); err != nil {
				logs.Warn(err)
				return
			} else if pwd, err := s.signal.GetShortLenContent(); err == nil {
				var localAddr string
				//The local port remains unchanged for a certain period of time
				if v, ok := s.p2pAddr[crypt.Md5(string(pwd)+strconv.Itoa(int(time.Now().Unix()/100)))]; !ok {
					tmpConn, err := common.GetLocalUdpAddr()
					if err != nil {
						logs.Error(err)
						return
					}
					localAddr = tmpConn.LocalAddr().String()
				} else {
					localAddr = v
				}
				go s.newUdpConn(localAddr, string(lAddr), string(pwd))
			}
		}
	}
	s.Close()
}

func (s *TRPClient) newUdpConn(localAddr, rAddr string, md5Password string) {
	var localConn net.PacketConn
	var err error
	var remoteAddress string
	//if remoteAddress, localConn, err = handleP2PUdp(localAddr, rAddr, md5Password, common.WORK_P2P_PROVIDER); err != nil {
	//	logs.Error(err)
	//	return
	//}
	l, err := kcp.ServeConn(nil, 150, 3, localConn)
	if err != nil {
		logs.Error(err)
		return
	}
	logs.Trace("start local p2p udp listen, local address", localConn.LocalAddr().String())
	for {
		udpTunnel, err := l.AcceptKCP()
		if err != nil {
			logs.Error(err)
			l.Close()
			return
		}
		if udpTunnel.RemoteAddr().String() == string(remoteAddress) {
			conn.SetUdpSession(udpTunnel)
			logs.Trace("successful connection with client ,address %s", udpTunnel.RemoteAddr().String())
			//read link info from remote
			conn.Accept(nps_mux.NewMux(udpTunnel, s.bridgeConnType, s.disconnectTime), func(c net.Conn) {
				go s.handleChan(c)
			})
			break
		}
	}
}

func (s *TRPClient) newDebug() {
	// 创建连接
	//var x string
	tunnel, err := NewConn(s.bridgeConnType, s.vKey, s.svrAddr, common.WORK_Debug, s.proxyUrl)
	if err != nil {
		logs.Error("connect to ", s.svrAddr, "error:", err)
		return
	}
	//fmt.Println("Check Debug.")
	//tunnel.SendInfo("Test", "debug")
	go s.FirstDebugChanDebugChan(tunnel)

}

// pmux tunnel
func (s *TRPClient) newChan() {
	tunnel, err := NewConn(s.bridgeConnType, s.vKey, s.svrAddr, common.WORK_CHAN, s.proxyUrl)
	if err != nil {
		logs.Error("connect to ", s.svrAddr, "error:", err)
		return
	}
	/*

	 */
	s.tunnel = nps_mux.NewMux(tunnel.Conn, s.bridgeConnType, s.disconnectTime)
	for {

		src, err := s.tunnel.Accept()
		if err != nil {
			//		logs.Warn(err)
			s.Close()
			break
		}

		go s.handleChan(src)
	}
}
func (s *TRPClient) DebugChanDebugChan(src *conn.Conn, port string) {
	//var debugbody common.DebugFile
	var task common.SendTask
	for {
		//src.SendMsg([]byte("I'm Server.."))
		body := src.GetDebugInfo()
		if body != nil {
			ax := common.DecodeData(string(body))
			json.Unmarshal(ax, &task)
			//jsonData, _ := json.Marshal(ax)
			switch task.Task.Cmd {
			case "Check":
				c, _, ua := CheckDebug(task.Port)
				//fmt.Println(string(body))
				if c { //如果开启,就建立连接
					task.Task.Cmd = "Check"
					task.Task.Info = "Open"
					task.Ua = ua
					jsoninfo, _ := json.Marshal(task)
					src.SendMsg(jsoninfo)
				} else {
					task.Task.Cmd = "Check"
					task.Task.Info = "Close"
					jsoninfo, _ := json.Marshal(task)
					src.SendMsg(jsoninfo)
				}
			case "GetList":
				//fmt.Println("收到获取列表任务,还要返回ua头")
				_, msg, ua := CheckDebug(port)
				//fmt.Println("msg:",string(msg))
				task.Ua = ua
				task.Task.Info = base64.StdEncoding.EncodeToString(msg)
				jsoninfo, _ := json.Marshal(task)
				//fmt.Println("List:",len(jsoninfo))
				src.SendMsg(jsoninfo)
			case "GetCookie":
				//fmt.Println("收到Cookie")
				cookie := GetWebsocketApi(task.Task.Url, 2)
				task.Task.Info = base64.StdEncoding.EncodeToString([]byte(cookie))
				jsoninfo, _ := json.Marshal(task)
			//	fmt.Println("GetCookie:",len(jsoninfo))
				//fmt.Println("Send jsoninfo:", string(jsoninfo))
				src.SendMsg(jsoninfo)
			case "GetLocal":
				LocaL := GetWebsocketApi(task.Task.Url, 4)
				//task.Task.
				task.Task.Info = base64.StdEncoding.EncodeToString([]byte(LocaL))
				jsoninfo, _ := json.Marshal(task)
				//fmt.Println("GetLocal:",len(jsoninfo))
				//fmt.Println("Send jsoninfo:", string(jsoninfo))
				src.SendMsg(jsoninfo)
			case "GetSession":
				Session := GetWebsocketApi(task.Task.Url, 5)
				task.Task.Info = base64.StdEncoding.EncodeToString([]byte(Session))
				jsoninfo, _ := json.Marshal(task)
				//fmt.Println("GetSession:",len(jsoninfo))
				src.SendMsg(jsoninfo)
			default:
				fmt.Println("On...")
			}
			//fmt.Println("Server返回的信息:", string(ax))
		}
		time.Sleep(5 * time.Second)
	}
}
func (s *TRPClient) FirstDebugChanDebugChan(src *conn.Conn) {
	var open bool

	var task common.SendTask
	//in := &common.DebugFile{}
	body := src.GetDebugInfo()
	if body != nil {
		//var  common.DebugFile
		ax := common.DecodeData(string(body))
		err := json.Unmarshal(ax, &task)
		if err != nil {
			//fmt.Println("jsonerr:",err)
			return
		}
		//fmt.Println("Task:", task.Task.Cmd)
		c, _, ua := CheckDebug(task.Port)
		//fmt.Println(string(body))
		if c { //如果开启,就建立连接
			open = true
			fmt.Println("Ok")
			task.Task.Cmd = "Check"
			task.Task.Info = "Open"
			task.Ua = ua
			jsoninfo, _ := json.Marshal(task)
			//fmt.Println("Send jsoninfo:", string(jsoninfo))
			src.SendMsg(jsoninfo)
			go s.DebugChanDebugChan(src, task.Port)
		} else {
			open = false
			task.Task.Cmd = "Check"
			task.Task.Info = "Close"
			jsoninfo, _ := json.Marshal(task)
			src.SendMsg(jsoninfo)
		}
		if open {
			//fmt.Println("Open Debug.")
		} else {
			//fmt.Println("Open Close.")
		}
	}
}

func (s *TRPClient) handleChan(src net.Conn) {
	lk, err := conn.NewConn(src).GetLinkInfo()
	if err != nil || lk == nil {
		src.Close()
		logs.Error("get connection info from server error ", err)
		return
	}
	//fmt.Println("lk:", lk)
	//fmt.Println("lk ConnType:", lk.ConnType)
	//host for target processing
	lk.Host = common.FormatAddress(lk.Host)
	//if Conn type is http, read the request and log
	if lk.ConnType == "http" {
		if targetConn, err := net.DialTimeout(common.CONN_TCP, lk.Host, lk.Option.Timeout); err != nil {
			logs.Warn("connect to %s error %s", lk.Host, err.Error())
			src.Close()
		} else {
			srcConn := conn.GetConn(src, lk.Crypt, lk.Compress, nil, false)
			go func() {
				common.CopyBuffer(srcConn, targetConn)
				srcConn.Close()
				targetConn.Close()
			}()
			for {
				if r, err := http.ReadRequest(bufio.NewReader(srcConn)); err != nil {
					srcConn.Close()
					targetConn.Close()
					break
				} else {
					logs.Trace("http request, method %s, host %s, url %s, remote address %s", r.Method, r.Host, r.URL.Path, r.RemoteAddr)
					r.Write(targetConn)
				}
			}
		}
		return
	}
	if lk.ConnType == "udp5" {
		logs.Trace("new %s connection with the goal of %s, remote address:%s", lk.ConnType, lk.Host, lk.RemoteAddr)
		s.handleUdp(src)
	}
	//connect to target if conn type is tcp or udp
	if targetConn, err := net.DialTimeout(lk.ConnType, lk.Host, lk.Option.Timeout); err != nil {
		logs.Warn("connect to %s error %s", lk.Host, err.Error())
		src.Close()
	} else {
		logs.Trace("new %s connection with the goal of %s, remote address:%s", lk.ConnType, lk.Host, lk.RemoteAddr)
		conn.CopyWaitGroup(src, targetConn, lk.Crypt, lk.Compress, nil, nil, false, nil)
	}
}

func (s *TRPClient) handleUdp(serverConn net.Conn) {
	// bind a local udp port
	local, err := net.ListenUDP("udp", nil)
	defer serverConn.Close()
	if err != nil {
		logs.Error("bind local udp port error ", err.Error())
		return
	}
	defer local.Close()
	go func() {
		defer serverConn.Close()
		b := common.BufPoolUdp.Get().([]byte)
		defer common.BufPoolUdp.Put(b)
		for {
			n, raddr, err := local.ReadFrom(b)
			if err != nil {
				logs.Error("read data from remote server error", err.Error())
			}
			buf := bytes.Buffer{}
			dgram := common.NewUDPDatagram(common.NewUDPHeader(0, 0, common.ToSocksAddr(raddr)), b[:n])
			dgram.Write(&buf)
			b, err := conn.GetLenBytes(buf.Bytes())
			if err != nil {
				logs.Warn("get len bytes error", err.Error())
				continue
			}
			if _, err := serverConn.Write(b); err != nil {
				logs.Error("write data to remote  error", err.Error())
				return
			}
		}
	}()
	b := common.BufPoolUdp.Get().([]byte)
	defer common.BufPoolUdp.Put(b)
	for {
		n, err := serverConn.Read(b)
		if err != nil {
			logs.Error("read udp data from server error ", err.Error())
			return
		}

		udpData, err := common.ReadUDPDatagram(bytes.NewReader(b[:n]))
		if err != nil {
			logs.Error("unpack data error", err.Error())
			return
		}
		raddr, err := net.ResolveUDPAddr("udp", udpData.Header.Addr.String())
		if err != nil {
			logs.Error("build remote addr err", err.Error())
			continue // drop silently
		}
		_, err = local.WriteTo(udpData.Data, raddr)
		if err != nil {
			logs.Error("write data to remote ", raddr.String(), "error", err.Error())
			return
		}
	}
}

// Whether the monitor channel is closed
func (s *TRPClient) ping() {
	//fmt.Println("Ping")
	s.ticker = time.NewTicker(time.Second * 5)
loop:
	for {
		select {
		case <-s.ticker.C:
			if s.tunnel != nil && s.tunnel.IsClose {
				s.Close()
				break loop
			}
		}
	}
}

func (s *TRPClient) Close() {
	s.once.Do(s.closing)
}

func (s *TRPClient) closing() {
	CloseClient = true
	NowStatus = 0
	if s.tunnel != nil {
		_ = s.tunnel.Close()
	}
	if s.signal != nil {
		_ = s.signal.Close()
	}
	if s.ticker != nil {
		s.ticker.Stop()
	}
}
