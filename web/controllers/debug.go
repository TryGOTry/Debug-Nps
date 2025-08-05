package controllers

import (
	"nslookup/lib/file"
	"nslookup/server"
	"strconv"
)

type DebugController struct {
	BaseController
}

func (s *DebugController) WebList() { //获取web列表
	id := s.GetString("client_id")
	ids, err := strconv.Atoi(id)
	if err != nil {
		s.AjaxErr("任务添加失败.")
		return
	}
	if s.Ctx.Request.Method == "GET" {
		s.Data["menu"] = "debug"
		s.SetInfo("debug")
		s.display("debug/weblist")
		list, _ := server.GetDebugWebList(ids)
		s.Data["ClientId"] = id
		if list.Task.Status {
			s.Data["Taskstuts"] = "Ok"
		} else {
			s.Data["Taskstuts"] = "No"
		}
		s.Data["Rettime"] = list.GetListTime
		if list.Debug {
			s.Data["c"] = list
		} else {
			s.Data["Debuginfo"] = "目标Debug关闭!"
		}
		return
	}
}
func (s *DebugController) AddListTask() { //新加获取web列表的任务
	id := s.GetString("client_id")
	ids, err := strconv.Atoi(id)
	if err != nil {
		s.AjaxErr("任务添加失败.")
		return
	}
	if s.Ctx.Request.Method == "POST" {
		s.Data["menu"] = "debug"
		s.SetInfo("debug")
		s.display("debug/addlisttask")
		list, _ := server.GetDebugWebList(ids)
		if list.Debug {
			list.Task.Cmd = "GetList"
			list.Task.Status = false
		} else {
			s.AjaxOk("目标Debug关闭!")
			return
		}
		file.Db.UpdateDebugClient(list, false)
		s.AjaxOk("任务添加成功.")
	}
	s.AjaxErr("任务添加失败.")
}

func (s *DebugController) AddDebugTask() { //新加获取debug任务
	data := s.GetTaskInfo()
	ids, err := strconv.Atoi(data.ClientID)
	if err != nil {
		s.AjaxErr("任务添加失败.")
		return
	}
	if s.Ctx.Request.Method == "POST" {
		s.Data["menu"] = "debug"
		s.SetInfo("debug")
		s.display("debug/adddebugtask")
		list, _ := server.GetDebugWebList(ids)
		var tasktype string
		switch data.Task {
		case "1":
			tasktype = "GetCookie"
		case "2":
			tasktype = "GetLocal"
		case "3":
			tasktype = "GetSession"
		default:
			s.AjaxErr("任务添加失败.")
			return
		}
		if list.Debug {
			list.Task.Cmd = tasktype
			list.Task.Url = data.WebURL
			list.Task.Status = false
		} else {
			s.AjaxOk("目标Debug关闭!")
			return
		}
		file.Db.UpdateDebugClient(list, false)
		s.AjaxOk(tasktype + "任务添加成功.")
	}
	s.AjaxErr("任务添加失败.")
}
