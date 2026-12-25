package main

import (
	"fmt"
	"log"
	"net"

	"sync"
	"time"
)

type RedisFuncs func(string) func()

// var
// Update Commands will
var mu sync.Mutex

//var z func()

type Application struct {
	RMap   map[string]any
	TTLMAP map[string]time.Time
	Addr   string
}

func main() {

	// scanner := bufio.NewScanner(os.Stdin)
	TTLMap := make(map[string]time.Time)
	Redis := make(map[string]any)
	addr := ":8000"
	app := &Application{
		RMap:   Redis,
		TTLMAP: TTLMap,
		Addr:   addr,
	}

	app.RMap["name"] = "zeeshan"
	server, err := net.Listen("tcp", app.Addr)
	if err != nil {
		log.Fatal("err ", err)
		return
	}
	fmt.Print("server started")
	go Connect()
	go gConnect()
	for {
		c, err := server.Accept()
		if err != nil {
			log.Fatal("err ", err)
		}

		go app.ListenToRequests(c)
	}

}
