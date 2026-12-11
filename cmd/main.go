package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"

	"strings"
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
}

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	TTLMap := make(map[string]time.Time)
	Redis := make(map[string]any)
	app := &Application{
		RMap:   Redis,
		TTLMAP: TTLMap,
	}
	go func() {
		servermux := http.NewServeMux()
		servermux.HandleFunc("/", Home)
		servermux.HandleFunc("POST /redis", app.RedisPost)
		//servermux.HandleFunc("GET /redis", Display)

		fmt.Print("server listening on 8000\n")
		err := http.ListenAndServe(":8000", servermux)
		if err != nil {
			fmt.Print("err here ->", err)
			return
		}
	}()
	fmt.Print(app.RMap)
	for scanner.Scan() {
		fmt.Print("\n  ")
		TEXT := scanner.Text()
		Mtext := strings.Fields(TEXT)

		AllFunc(Mtext, Redis, TTLMap)
	}
	if err := scanner.Err(); err != nil {
		fmt.Print(err)
	}

}
