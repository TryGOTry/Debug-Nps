package conn

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/astaxie/beego/logs"
	"nslookup/lib/config"
	"nslookup/lib/goroutine"

	"github.com/xtaci/kcp-go"
	"nslookup/lib/common"
	"nslookup/lib/crypt"
	"nslookup/lib/file"
	"nslookup/lib/pmux"
	"nslookup/lib/rate"
)

type Conn struct {
	TypeVal string
	Conn    net.Conn
	Rb      []byte
}

// new conn
func NewConn(conn net.Conn) *Conn {
	return &Conn{Conn: conn}
}
func removeZeroBytes(input []byte) []byte {
	result := make([]byte, 0, len(input))
	for _, b := range input {
		if b != 0 {
			result = append(result, b)
		}
	}
	return result
}
func (s *Conn) readDebugRequest() (body []byte, err error) {
	// 读取长度前缀
	lengthBytes := make([]byte, 4)
	_, err = s.Read(lengthBytes)
	if err != nil {
		return nil, err
	}

	// 解析消息长度
	messageLength := binary.BigEndian.Uint32(lengthBytes)
	//fmt.Println("messageLength:", messageLength)
	if messageLength>30007{
		return nil, err
	}
	// 读取消息内容
	messageBytes := make([]byte, messageLength)
	bytesRead := 0
	for bytesRead < int(messageLength) {
		n, err := s.Read(messageBytes[bytesRead:])
		if err != nil {
			return nil, err
		}
		bytesRead += n
	}
	var msContent string
	// 解析消息内容
	message := string(messageBytes)
	//fmt.Println("message:", message)
	if !strings.HasPrefix(message, "start@@") || !strings.HasSuffix(message, "@@end") {
		return []byte(message), nil
	} else {
		msContent = message
	}

	//fmt.Println("ms的内容是:", len(msContent))
	return []byte(msContent), nil
}

//func (s *Conn) readDebugRequest(buf []byte) (body []byte, n int, err error) {
//	var x []byte
//	var rd int
//	var first  = false
//
//	for {
//		if first {
//			x = nil
//		}
//		rd, err = s.Read(buf[n:])
//		if err != nil {
//			return
//		}
//		body = removeZeroBytes(buf[:n+rd]) // 只使用当前读取的数据
//		x = append(x, body...)
//		bodys := string(x)
//
//		if strings.Contains(bodys, "@@end") {
//			startIdx := strings.Index(bodys, "Start@@") + len("Start@@")
//			endIdx := strings.Index(bodys, "@@end")
//			msContent := bodys[startIdx:endIdx]
//			x = []byte(msContent)
//			first = true
//			fmt.Println("ms的内容是:", msContent)
//			return x, rd, err
//		}else {
//			first = false
//		}
//	}
//}

func (s *Conn) SendMsg(msg []byte) {
	//fmt.Println("msg:",string(msg))
	ms := common.EncodeData(msg)
	//fmt.Println("LenEncode:", len(ms))
	if len(ms) > 30000 {
		var x []byte
		chunkSize := 30000                                   // 切片大小为1MB
		totalChunks := (len(ms) + chunkSize - 1) / chunkSize // 向上取整
		//fmt.Println("totalChunks:", totalChunks)
		for i := 0; i < totalChunks; i++ {
			fmt.Println("Go...:", i)
			start := i * chunkSize
			end := (i + 1) * chunkSize
			if end > len(ms) {
				end = len(ms) // 最后一个切片可能不够 chunkSize 大小
			}
			chunk := ms[start:end]
			x = []byte(chunk)
			if i == 0 {
				x = append([]byte("start@@"), x...)
				//fmt.Println("x:",string(x))
			}

			if i == totalChunks-1 {
				// 如果是最后一个片段，添加 "@@end"
				x = append(x, []byte("@@end")...)
			}
			length := len(x)
			//fmt.Println("length:", length)
			lengthBytes := make([]byte, 4)
			binary.BigEndian.PutUint32(lengthBytes, uint32(length))
			_, err := s.Write(append(lengthBytes, x...))
			if err != nil {
				fmt.Println("Error sending part:", err)
				return
			}
			time.Sleep(time.Second)
		}
	} else {
		message := "start@@" + ms + "@@end"
		length := len(message)
		lengthBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(lengthBytes, uint32(length))
		// 发送长度前缀和消息内容
		//fmt.Println("lengthBytes:",string(append(lengthBytes, []byte(message)...)))
		s.Write(append(lengthBytes, []byte(message)...))
		//s.Write([]byte("Start@@" + ms + "@@end"))
	}
}

func (s *Conn) readRequest(buf []byte) (body []byte, n int, err error) {
	var rd int
	for {
		rd, err = s.Read(buf[n:])
		if err != nil {
			return
		}
		n += rd
		if n < 4 {
			continue
		}
		body = buf
		//fmt.Println("string(buf):", string(buf[n-4:n]))
		if string(buf[n-4:n]) == "\r\n\r\n" {
			return
		}
		// buf is full, can't contain the request
		if n == cap(buf) {
			err = io.ErrUnexpectedEOF
			return
		}
	}
}
func (s *Conn) GetDebugInfo() []byte {
	var body []byte
	for {
		data, err := s.readDebugRequest()
		if err != nil {
			break // 处理错误或连接关闭
		}
		if data != nil {
			if strings.Contains(string(data), "@@end") && strings.Contains(string(data), "start@@") {//如果一次性发包符合,那就直接返回
				startIdx := strings.Index(string(data), "start@@") + len("start@@")
				endIdx := strings.Index(string(data), "@@end")
				msContent := string(data)[startIdx:endIdx]
				body = []byte(msContent)
				//fmt.Println("123123ms的内容是:", msContent)
				break
			} else if len(data) == 30007 && strings.Contains(string(data), "start@@") {
				body = append(body, data...)
				//fmt.Println("First:start@@")
			}else if len(data) !=30000&& !strings.Contains(string(data), "@@end")  {
				fmt.Println("错误数据")
				//fmt.Println("string:",string(data))
			}else {
				body = append(body, data...)
				if strings.Contains(string(body), "@@end") && strings.Contains(string(body), "start@@") {
					startIdx := strings.Index(string(body), "start@@") + len("start@@")
					endIdx := strings.Index(string(body), "@@end")
					msContent := string(body)[startIdx:endIdx]
					body = []byte(msContent)
					//fmt.Println("hello的内容是:", len(msContent))
					break
				}
			}
		}
	}
	return body
}

//func (s *Conn) GetDebugInfo() []byte {
//	var fullData []byte
//
//	for {
//		// 读取长度前缀
//		lengthBytes := make([]byte, 4)
//		_, err := s.Read(lengthBytes)
//		if err != nil {
//			return nil
//		}
//
//		// 解析消息长度
//		messageLength := binary.BigEndian.Uint32(lengthBytes)
//		fmt.Println("messageLength:",messageLength)
//		// 读取消息内容
//		messageBytes := make([]byte, messageLength)
//		_, err = s.Read(messageBytes)
//		if err != nil {
//			return nil
//		}
//		// 将消息内容追加到完整数据中
//		fullData = append(fullData, messageBytes...)
//
//		//fmt.Println(string(fullData))
//		// 如果消息内容包含 "@@end"，表示所有分片已接收完毕
//		if strings.Contains(string(fullData), "@@end")&&strings.Contains(string(fullData), "start@@") {
//			fmt.Println("break")
//			break
//		}
//	}
//	fmt.Println("fullData:",len(fullData))
//	os.WriteFile("test.txt",fullData,0644)
//	// 在完整数据中查找 "start@@" 和 "@@end" 之间的内容
//	startIdx := strings.Index(string(fullData), "start@@") + len("start@@")
//	endIdx := strings.Index(string(fullData), "@@end")
//	if startIdx == -1 || endIdx == -1 {
//		return nil
//	}
//	msContent := fullData[startIdx:endIdx]
//	return []byte(msContent)
//}


//func (s *Conn) GetDebugInfo() []byte {
//	var b [32 * 1024]byte
//	//var n int
//	//var err error
//	body, _, err := s.readDebugRequest(b[:])
//	if err != nil {
//		return nil
//	}
//	//bb := string(body)
//	//fmt.Println("bb:", bb)
//	//bb = strings.Replace(bb, "@@end", "", 1)
//	return body
//}


// get host 、connection type、method...from connection
func (s *Conn) GetHost() (method, address string, rb []byte, err error, r *http.Request) {
	var b [32 * 1024]byte
	var n int
	if _, n, err = s.readRequest(b[:]); err != nil {
		return
	}
	rb = b[:n]
	r, err = http.ReadRequest(bufio.NewReader(bytes.NewReader(rb)))
	if err != nil {
		return
	}
	hostPortURL, err := url.Parse(r.Host)
	if err != nil {
		address = r.Host
		err = nil
		return
	}
	if hostPortURL.Opaque == "443" {
		if strings.Index(r.Host, ":") == -1 {
			address = r.Host + ":443"
		} else {
			address = r.Host
		}
	} else {
		if strings.Index(r.Host, ":") == -1 {
			address = r.Host + ":80"
		} else {
			address = r.Host
		}
	}
	return
}

func (s *Conn) GetShortLenContent() (b []byte, err error) {
	var l int
	if l, err = s.GetLen(); err != nil {
		return
	}
	if l < 0 || l > 32<<10 {
		err = errors.New("read length error")
		return
	}
	return s.GetShortContent(l)
}

func (s *Conn) GetShortContent(l int) (b []byte, err error) {
	buf := make([]byte, l)
	return buf, binary.Read(s, binary.LittleEndian, &buf)
}

// 读取指定长度内容
func (s *Conn) ReadLen(cLen int, buf []byte) (int, error) {
	if cLen > len(buf) || cLen <= 0 {
		return 0, errors.New("长度错误" + strconv.Itoa(cLen))
	}
	if n, err := io.ReadFull(s, buf[:cLen]); err != nil || n != cLen {
		return n, errors.New("Error reading specified length " + err.Error())
	}
	return cLen, nil
}

func (s *Conn) GetLen() (int, error) {
	var l int32
	err := binary.Read(s, binary.LittleEndian, &l)
	return int(l), err
}

func (s *Conn) WriteLenContent(buf []byte) (err error) {
	var b []byte
	if b, err = GetLenBytes(buf); err != nil {
		return
	}
	return binary.Write(s.Conn, binary.LittleEndian, b)
}

// read flag
func (s *Conn) ReadFlag() (string, error) {
	buf := make([]byte, 4)
	return string(buf), binary.Read(s, binary.LittleEndian, &buf)
}

// set alive
func (s *Conn) SetAlive(tp string) {
	switch s.Conn.(type) {
	case *kcp.UDPSession:
		s.Conn.(*kcp.UDPSession).SetReadDeadline(time.Time{})
	case *net.TCPConn:
		conn := s.Conn.(*net.TCPConn)
		conn.SetReadDeadline(time.Time{})
		//conn.SetKeepAlive(false)
		//conn.SetKeepAlivePeriod(time.Duration(2 * time.Second))
	case *pmux.PortConn:
		s.Conn.(*pmux.PortConn).SetReadDeadline(time.Time{})
	}
}

// set read deadline
func (s *Conn) SetReadDeadlineBySecond(t time.Duration) {
	switch s.Conn.(type) {
	case *kcp.UDPSession:
		s.Conn.(*kcp.UDPSession).SetReadDeadline(time.Now().Add(time.Duration(t) * time.Second))
	case *net.TCPConn:
		s.Conn.(*net.TCPConn).SetReadDeadline(time.Now().Add(time.Duration(t) * time.Second))
	case *pmux.PortConn:
		s.Conn.(*pmux.PortConn).SetReadDeadline(time.Now().Add(time.Duration(t) * time.Second))
	}
}

// get link info from conn
func (s *Conn) GetLinkInfo() (lk *Link, err error) {
	err = s.getInfo(&lk)
	return
}

// send info for link
func (s *Conn) SendHealthInfo(info, status string) (int, error) {
	raw := bytes.NewBuffer([]byte{})
	common.BinaryWrite(raw, info, status)
	return s.Write(raw.Bytes())
}

// get health info from conn
func (s *Conn) GetHealthInfo() (info string, status bool, err error) {
	var l int
	buf := common.BufPoolMax.Get().([]byte)
	defer common.PutBufPoolMax(buf)
	if l, err = s.GetLen(); err != nil {
		return
	} else if _, err = s.ReadLen(l, buf); err != nil {
		return
	} else {
		arr := strings.Split(string(buf[:l]), common.CONN_DATA_SEQ)
		if len(arr) >= 2 {
			fmt.Println("GetHealthInfo:", arr[0])
			return arr[0], common.GetBoolByStr(arr[1]), nil
		}
	}
	return "", false, errors.New("receive health info error")
}

// get task info
func (s *Conn) GetHostInfo() (h *file.Host, err error) {
	err = s.getInfo(&h)
	h.Id = int(file.GetDb().JsonDb.GetHostId())
	h.Flow = new(file.Flow)
	h.NoStore = true
	return
}

// get task info
func (s *Conn) GetConfigInfo() (c *file.Client, err error) {
	err = s.getInfo(&c)
	c.NoStore = true
	c.Status = true
	if s.TypeVal == common.WORK_Debug {
		fmt.Println("Debug-Open!")
		c.DebugStatus = true
	}
	if c.Flow == nil {
		c.Flow = new(file.Flow)
	}
	c.NoDisplay = false
	return
}

// get task info
func (s *Conn) GetTaskInfo() (t *file.Tunnel, err error) {
	err = s.getInfo(&t)
	t.Id = int(file.GetDb().JsonDb.GetTaskId())
	t.NoStore = true
	t.Flow = new(file.Flow)
	return
}

// send  info
/*
这里直接进行异或处理，用server的机器码来进行加密
*/
func (s *Conn) SendInfo(t interface{}, flag string) (int, error) {
	/*
		The task info is formed as follows:
		+----+-----+---------+
		|type| len | content |
		+----+---------------+
		| 4  |  4  |   ...   |
		+----+---------------+
	*/
	var TypeLen_Flag bool
	TypeLen_Flag = false
	raw := bytes.NewBuffer([]byte{})
	if flag != "" {
		binary.Write(raw, binary.LittleEndian, []byte(flag))
		TypeLen_Flag = true
	}
	b, err := json.Marshal(t)
	if err != nil {
		return 0, err
	}
	lenBytes, err := GetLenBytes(b)
	if err != nil {
		return 0, err
	}
	binary.Write(raw, binary.LittleEndian, lenBytes)
	// fmt.Printf("raw.Bytes(): %v\n", raw.Bytes())
	// key := []byte(config.RandomKeyServer)
	// fmt.Printf("key: %v\n", key)
	// fmt.Printf("raw.Bytes(): %v\n", raw.Bytes())
	// fmt.Printf("string(raw.Bytes()): %v\n", string(raw.Bytes()))
	/*
		这里有问题的点在于，如果要进行type的连接，这里是无法进行创建的，因为Base_XorEncode中只进行了前4个不进行
		编码，如果要多于四个，就会出现报错的问题
	*/
	// fmt.Printf("key0: %v\n", key)
	// fmt.Printf("raw.Bytes(): %v\n", raw.Bytes())
	New_data := config.Base_XorEncode(raw.Bytes(), 0x12, TypeLen_Flag)
	// fmt.Printf("New_data: %v\n", New_data)
	// fmt.Printf("New_data: %v\n", New_data)
	return s.Write(New_data)
	// return s.Write(raw.Bytes())
}

// get task info
func (s *Conn) getInfo(t interface{}) (err error) {
	var l int
	buf := common.BufPoolMax.Get().([]byte)
	defer common.PutBufPoolMax(buf)
	if l, err = s.GetLen(); err != nil {
		return
	} else if _, err = s.ReadLen(l, buf); err != nil {
		return
	} else {

		OldData := config.Base_XorDecode(buf[:l], 0x12)
		// fmt.Printf("OldData: %v\n", OldData)
		// OldData := config.Base_Xor(buf[:l], key[4])
		// fmt.Printf("string(buf[	:l]): %v\n", string(buf[:l]))
		json.Unmarshal(OldData[:l], &t)

		// json.Unmarshal(buf[:l], &t)
	}
	return
}

// close
func (s *Conn) Close() error {
	return s.Conn.Close()
}

// write
func (s *Conn) Write(b []byte) (int, error) {
	return s.Conn.Write(b)
}

// read
func (s *Conn) Read(b []byte) (n int, err error) {
	if s.Rb != nil {
		//if the rb is not nil ,read rb first
		if len(s.Rb) > 0 {
			n = copy(b, s.Rb)
			s.Rb = s.Rb[n:]
			return
		}
		s.Rb = nil
	}
	return s.Conn.Read(b)
}

// write sign flag
func (s *Conn) WriteClose() (int, error) {
	return s.Write([]byte(common.RES_CLOSE))
}

// write main
func (s *Conn) WriteMain() (int, error) {
	return s.Write([]byte(common.WORK_MAIN))
}

// write main
func (s *Conn) WriteConfig() (int, error) {
	return s.Write([]byte(common.WORK_CONFIG))
}

// write chan
func (s *Conn) WriteChan() (int, error) {
	return s.Write([]byte(common.WORK_CHAN))
}

// get task or host result of add
func (s *Conn) GetAddStatus() (b bool) {
	binary.Read(s.Conn, binary.LittleEndian, &b)
	return
}

func (s *Conn) WriteAddOk() error {
	return binary.Write(s.Conn, binary.LittleEndian, true)
}

func (s *Conn) WriteAddFail() error {
	defer s.Close()
	return binary.Write(s.Conn, binary.LittleEndian, false)
}

func (s *Conn) LocalAddr() net.Addr {
	return s.Conn.LocalAddr()
}

func (s *Conn) RemoteAddr() net.Addr {
	return s.Conn.RemoteAddr()
}

func (s *Conn) SetDeadline(t time.Time) error {
	return s.Conn.SetDeadline(t)
}

func (s *Conn) SetWriteDeadline(t time.Time) error {
	return s.Conn.SetWriteDeadline(t)
}

func (s *Conn) SetReadDeadline(t time.Time) error {
	return s.Conn.SetReadDeadline(t)
}

// get the assembled amount data(len 4 and content)
func GetLenBytes(buf []byte) (b []byte, err error) {
	//fmt.Println("buf:", string(buf))
	raw := bytes.NewBuffer([]byte{})
	if err = binary.Write(raw, binary.LittleEndian, int32(len(buf))); err != nil {
		return
	}
	if err = binary.Write(raw, binary.LittleEndian, buf); err != nil {
		return
	}
	b = raw.Bytes()
	return
}

// udp connection setting
func SetUdpSession(sess *kcp.UDPSession) {
	sess.SetStreamMode(true)
	sess.SetWindowSize(1024, 1024)
	sess.SetReadBuffer(64 * 1024)
	sess.SetWriteBuffer(64 * 1024)
	sess.SetNoDelay(1, 10, 2, 1)
	sess.SetMtu(1600)
	sess.SetACKNoDelay(true)
	sess.SetWriteDelay(false)
}

// conn1 mux conn
func CopyWaitGroup(conn1, conn2 net.Conn, crypt bool, snappy bool, rate *rate.Rate, flow *file.Flow, isServer bool, rb []byte) {
	//var in, out int64
	//var wg sync.WaitGroup
	connHandle := GetConn(conn1, crypt, snappy, rate, isServer)
	if rb != nil {
		connHandle.Write(rb)
	}
	//go func(in *int64) {
	//	wg.Add(1)
	//	*in, _ = common.CopyBuffer(connHandle, conn2)
	//	connHandle.Close()
	//	conn2.Close()
	//	wg.Done()
	//}(&in)
	//out, _ = common.CopyBuffer(conn2, connHandle)
	//connHandle.Close()
	//conn2.Close()
	//wg.Wait()
	//if flow != nil {
	//	flow.Add(in, out)
	//}
	wg := new(sync.WaitGroup)
	wg.Add(1)
	err := goroutine.CopyConnsPool.Invoke(goroutine.NewConns(connHandle, conn2, flow, wg))
	wg.Wait()
	if err != nil {
		logs.Error(err)
	}
}

// get crypt or snappy conn
func GetConn(conn net.Conn, cpt, snappy bool, rt *rate.Rate, isServer bool) io.ReadWriteCloser {
	if cpt {
		if isServer {
			return rate.NewRateConn(crypt.NewTlsServerConn(conn), rt)
		}
		return rate.NewRateConn(crypt.NewTlsClientConn(conn), rt)
	} else if snappy {
		return rate.NewRateConn(NewSnappyConn(conn), rt)
	}
	return rate.NewRateConn(conn, rt)
}

type LenConn struct {
	conn io.Writer
	Len  int
}

func NewLenConn(conn io.Writer) *LenConn {
	return &LenConn{conn: conn}
}
func (c *LenConn) Write(p []byte) (n int, err error) {
	n, err = c.conn.Write(p)
	c.Len += n
	return
}
func RemoteConfig(host string) (b []byte, err error) { //增加的远端拉取认证功能
	c, err2 := net.Dial("tcp", host)
	if err2 != nil {
		return nil, err2
	}
	connNew := NewConn(c)
	b2, err3 := common.ConfigEncode()
	if err3 != nil {
		return nil, err3
	}
	err4 := connNew.WriteLenContent(b2)
	if err4 != nil {
		return nil, err4
	}
	connNew.SetReadDeadlineBySecond(time.Duration(5))
	b3, err5 := connNew.GetShortLenContent()
	if err5 != nil {
		return nil, err5
	}
	if len(b3) == 32 {
		return nil, errors.New("Server Wrong")
	}
	b4, err6 := common.ConfigDecode(b3)
	if err6 != nil {
		return nil, err6
	}
	// fmt.Printf("string(b4): %v\n", string(b4))
	return b4, nil
}
