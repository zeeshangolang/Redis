package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

func Home(w http.ResponseWriter, r *http.Request) {

	files := []string{
		"./ui/base.html",
		"./ui/home.html",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		fmt.Print("error at parsing", err)
		return
	}
	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		fmt.Print("error at parsing", err)
		return
	}
}

func (app *Application) RedisPost(w http.ResponseWriter, r *http.Request) {

	err := r.ParseForm()
	if err != nil {
		fmt.Print(ErrParsingForm, err)
		return
	}

	formVal := r.PostForm.Get("formvall")

	fmt.Print("\n", "this could be resaon->", formVal, "\n")
	Command := strings.Fields(formVal)
	Resp := RespProtocol(Command)
	//_ = RespParser(Resp)
	Newvalue := RespParser(Resp)
	ReturendVal := HandlersFunc(Command, app.RMap, app.TTLMAP)
	newVal := fmt.Sprintf("%v", ReturendVal)
	w.Header().Set("formval", newVal)
	Display(w, r, newVal, Newvalue)

}

type Tempval struct {
	Vl   any
	Resp []string
}

func Display(w http.ResponseWriter, r *http.Request, vl any, resp []string) {

	files := []string{
		"./ui/base.html",
		"./ui/result.html",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		fmt.Print("error at parsing", err)
		return
	}
	fmt.Print("\n", "this is REEE:", vl, "\n")
	//ReturendVal = "this is new"

	data := Tempval{Vl: vl, Resp: resp}
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Print("error at parsing", err)
		return
	}

}
