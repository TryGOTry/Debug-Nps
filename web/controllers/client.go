package controllers

import (
	"encoding/json"
	"github.com/astaxie/beego"
	"nslookup/lib/common"
	"nslookup/lib/crypt"
	"nslookup/lib/file"
	"nslookup/lib/rate"
	"nslookup/server"
	"strconv"
)

type ClientController struct {
	BaseController
}

func (s *ClientController) List() {
	if s.Ctx.Request.Method == "GET" {
		s.Data["menu"] = "client"
		s.SetInfo("client")
		s.display("client/list")
		return
	}
	start, length := s.GetAjaxParams()
	clientIdSession := s.GetSession("clientId")
	var clientId int
	if clientIdSession == nil {
		clientId = 0
	} else {
		clientId = clientIdSession.(int)
	}
	list, cnt := server.GetClientList(start, length, s.getEscapeString("search"), s.getEscapeString("sort"), s.getEscapeString("order"), clientId)
	cmd := make(map[string]interface{})
	ip := s.Ctx.Request.Host
	cmd["ip"] = common.GetIpByAddr(ip)
	cmd["bridgeType"] = beego.AppConfig.String("bridge_type")
	cmd["bridgePort"] = server.Bridge.TunnelPort
	s.AjaxTable(list, cnt, cnt, cmd)
}

// 添加客户端
func (s *ClientController) Add() {
	if s.Ctx.Request.Method == "GET" {
		s.Data["menu"] = "client"
		s.SetInfo("add client")
		s.display()
	} else {
		var ax common.ClintInfo
		ip := s.Ctx.Request.Host
		ip = common.GetIpByAddr(ip)
		ip = ip + ":" + strconv.Itoa(server.Bridge.TunnelPort)
		id := int(file.GetDb().JsonDb.GetClientId())
		vkey := s.getEscapeString("vkey")
		if vkey == "" {
			vkey = crypt.GetRandomString(16)
		}
		ax.Ip = ip
		ax.Key = vkey
		jsdata, _ := json.Marshal(ax)
		encodec := common.EncodeData(jsdata)
		user := s.getEscapeString("u")
		pass := s.getEscapeString("p")
		if user == "" {
			user = crypt.GetRandomString(8)
		}
		if pass == "" {
			pass = crypt.GetRandomString(8)
		}
		t := &file.Client{
			EncodeClient: encodec,
			VerifyKey:    vkey,
			Id:           id,
			Status:       true,
			Remark:       s.getEscapeString("remark"),
			Cnf: &file.Config{
				U:        user,
				P:        pass,
				Compress: common.GetBoolByStr(s.getEscapeString("compress")),
				Crypt:    s.GetBoolNoErr("crypt"),
			},
			Debug:           s.getEscapeString("debug"),
			ConfigConnAllow: s.GetBoolNoErr("config_conn_allow"),
			RateLimit:       s.GetIntNoErr("rate_limit"),
			MaxConn:         s.GetIntNoErr("max_conn"),
			WebUserName:     s.getEscapeString("web_username"),
			WebPassword:     s.getEscapeString("web_password"),
			MaxTunnelNum:    s.GetIntNoErr("max_tunnel"),
			Flow: &file.Flow{
				ExportFlow: 0,
				InletFlow:  0,
				FlowLimit:  int64(s.GetIntNoErr("flow_limit")),
			},
		}
		if err := file.GetDb().NewClient(t); err != nil {
			s.AjaxErr(err.Error())
		}
		debugs := &common.DebugFile{
			Id:     id,
			Remake: s.getEscapeString("remark"),
			Debug:  true,
			Port:   s.getEscapeString("debug"),
			Task: &common.DebugTask{
				Cmd:    "Check",
				Status: false,
			},
			Ua:      "null",
			WebList: nil,
		}
		if err := file.GetDb().NewDebug(debugs); err != nil {
			s.AjaxErr(err.Error())
		}
		s.AjaxOk("add success")
	}
}
func (s *ClientController) GetClient() {
	if s.Ctx.Request.Method == "POST" {
		id := s.GetIntNoErr("id")
		data := make(map[string]interface{})
		if c, err := file.GetDb().GetClient(id); err != nil {
			data["code"] = 0
		} else {
			data["code"] = 1
			data["data"] = c
		}
		s.Data["json"] = data
		s.ServeJSON()
	}
}

// 修改客户端
func (s *ClientController) Edit() {
	id := s.GetIntNoErr("id")
	if s.Ctx.Request.Method == "GET" {
		s.Data["menu"] = "client"
		if c, err := file.GetDb().GetClient(id); err != nil {
			s.error()
		} else {
			s.Data["c"] = c
		}
		s.SetInfo("edit client")
		s.display()
	} else {
		if c, err := file.GetDb().GetClient(id); err != nil {
			s.error()
		} else {
			debugclient, _ := file.GetDb().GetClientDebug(id)
			if s.getEscapeString("web_username") != "" {
				if s.getEscapeString("web_username") == beego.AppConfig.String("web_username") || !file.GetDb().VerifyUserName(s.getEscapeString("web_username"), c.Id) {
					s.AjaxErr("web login username duplicate, please reset")
					return
				}
			}
			if s.GetSession("isAdmin").(bool) {
				if !file.GetDb().VerifyVkey(s.getEscapeString("vkey"), c.Id) {
					s.AjaxErr("Vkey duplicate, please reset")
					return
				}
				var ax common.ClintInfo
				ip := s.Ctx.Request.Host
				ip = common.GetIpByAddr(ip)
				ip = ip + ":" + strconv.Itoa(server.Bridge.TunnelPort)
				c.VerifyKey = s.getEscapeString("vkey")
				ax.Ip = ip
				ax.Key = c.VerifyKey
				jsdata, _ := json.Marshal(ax)
				encodec := common.EncodeData(jsdata)
				c.EncodeClient = encodec
				c.Flow.FlowLimit = int64(s.GetIntNoErr("flow_limit"))
				c.RateLimit = s.GetIntNoErr("rate_limit")
				c.MaxConn = s.GetIntNoErr("max_conn")
				c.MaxTunnelNum = s.GetIntNoErr("max_tunnel")
			}
			if c.Debug != s.getEscapeString("debug") {
				debugclient.Task.Cmd = "Check"
				debugclient.Task.Status = false
				c.DebugStatus = false
			}
			c.Debug = s.getEscapeString("debug")
			c.Remark = s.getEscapeString("remark")
			c.Cnf.U = s.getEscapeString("u")
			c.Cnf.P = s.getEscapeString("p")
			c.Cnf.Compress = common.GetBoolByStr(s.getEscapeString("compress"))
			c.Cnf.Crypt = s.GetBoolNoErr("crypt")
			b, err := beego.AppConfig.Bool("allow_user_change_username")
			if s.GetSession("isAdmin").(bool) || (err == nil && b) {
				c.WebUserName = s.getEscapeString("web_username")
			}
			c.WebPassword = s.getEscapeString("web_password")
			c.ConfigConnAllow = s.GetBoolNoErr("config_conn_allow")
			if c.Rate != nil {
				c.Rate.Stop()
			}
			if c.RateLimit > 0 {
				c.Rate = rate.NewRate(int64(c.RateLimit * 1024))
				c.Rate.Start()
			} else {
				c.Rate = rate.NewRate(int64(2 << 23))
				c.Rate.Start()
			}
			debugclient.Remake = c.Remark
			debugclient.Port = c.Debug
			debugclient.Task.Cmd = "Check"
			debugclient.Task.Status = false
			file.GetDb().UpdateDebugClient(debugclient, true)
			file.GetDb().JsonDb.StoreClientsToJsonFile()
			file.GetDb().JsonDb.StoreDebugsToJsonFile()
		}
		s.AjaxOk("save success")
	}
}

// 更改状态
func (s *ClientController) ChangeStatus() {
	id := s.GetIntNoErr("id")
	if client, err := file.GetDb().GetClient(id); err == nil {
		client.Status = s.GetBoolNoErr("status")
		if client.Status == false {
			server.DelClientConnect(client.Id)
		}
		client.DebugStatus = false
		debugclient, _ := file.GetDb().GetClientDebug(id)
		debugclient.Task.Cmd = "Check"
		debugclient.Debug = true
		file.GetDb().JsonDb.StoreClientsToJsonFile()
		file.GetDb().UpdateDebugClient(debugclient, true)
		file.GetDb().JsonDb.StoreDebugsToJsonFile()
		s.AjaxOk("modified success")
	}
	s.AjaxErr("modified fail")
}

// 删除客户端
func (s *ClientController) Del() {
	id := s.GetIntNoErr("id")
	if err := file.GetDb().DelClient(id); err != nil {
		s.AjaxErr("delete error")
	}
	server.DelTunnelAndHostByClientId(id, false)
	server.DelClientConnect(id)
	s.AjaxOk("delete success")
}
