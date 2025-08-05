package main

import (
	"encoding/json"
	"flag"
	"nslookup/lib/install"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/astaxie/beego/logs"
	"github.com/kardianos/service"
	"nslookup/client"
	"nslookup/lib/common"
)

var (

	serverInfo = flag.String("x", "hello", "code") //连接信息加密
	serverAddr string
	verifyKey  string
	//logType        = flag.String("log", "stdout", "Log output mode（stdout|file）")
	connType       = flag.String("type", "tcp", "Connection type with the server（kcp|tcp）")
	proxyUrl       = flag.String("proxy", "", "proxy socks5 url(eg:socks5://111:222@127.0.0.1:9007)")
	disconnectTime = flag.Int("disconnect_timeout", 60, "not receiving check packet times, until timeout will disconnect the client")
)

func main() {
	flag.Parse()
	logs.Reset()
	logs.EnableFuncCallDepth(true)
	logs.SetLogFuncCallDepth(3)
	info := common.DecodeData(*serverInfo) //解密
	if info == nil {                       //解密失败就退出
		os.Exit(1)
	}
	var i common.ClintInfo
	err := json.Unmarshal(info, &i)
	if err != nil {
		os.Exit(1)
	}
	serverAddr = i.Ip
	verifyKey = i.Key
	options := make(service.KeyValue)
	svcConfig := &service.Config{
		Name:        "X",
		DisplayName: "X",
		Description: "x",
		Option:      options,
	}
	if !common.IsWindows() {
		svcConfig.Dependencies = []string{
			"Requires=network.target",
			"After=network-online.target syslog.target"}
		svcConfig.Option["SystemdScript"] = install.SystemdScript
		svcConfig.Option["SysvScript"] = install.SysvScript
	}
	svcConfig.Arguments = append(svcConfig.Arguments, "-debug=false")
	prg := &npc{
		exit: make(chan struct{}),
	}
	s, err := service.New(prg, svcConfig)
	if err != nil {
		logs.Error(err, "service function disabled")
		/*
			这里进来
		*/
		run()
		// run without service
		wg := sync.WaitGroup{}
		wg.Add(1)
		wg.Wait()
		return
	}

	s.Run()
}

type npc struct {
	exit chan struct{}
}

func (p *npc) Start(s service.Service) error {
	go p.run()
	return nil
}
func (p *npc) Stop(s service.Service) error {
	close(p.exit)
	if service.Interactive() {
		os.Exit(0)
	}
	return nil
}

func (p *npc) run() error {
	defer func() {
		if err := recover(); err != nil {
			const size = 64 << 10
			buf := make([]byte, size)
			buf = buf[:runtime.Stack(buf, false)]
			logs.Warning("npc: panic serving %v: %v\n%s", err, string(buf))
		}
	}()
	run()
	select {
	case <-p.exit:
		logs.Warning("stop...")
	}
	return nil
}

func run() {
	if verifyKey != "" && serverAddr != "" {
		go func() {
			for {
				client.NewRPClient(serverAddr, verifyKey, *connType, *proxyUrl, nil, *disconnectTime).Start()
				logs.Info("Client closed! It will be reconnected in five seconds")
				time.Sleep(time.Second * 5)
			}
		}()
	} else {
		os.Exit(0)
	}
}
