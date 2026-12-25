package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"
)

func AllFunc(InputValues []string, MAp map[string]any, TTLMAP map[string]time.Time) any {

	var ReturnVal any

	length := len(InputValues)

	switch {

	case length == 2 && InputValues[0] == "GET":
		ReturnVal = GetFunc(InputValues[1], MAp)
		fmt.Print(ReturnVal, "\n")
		return ReturnVal

	case length == 3 && InputValues[0] == "SET":
		MAp[InputValues[1]] = InputValues[2]
		ReturnVal = "Ok\n"
		fmt.Print(ReturnVal, "\n")

	case length <= 2 && InputValues[0] == "Ping":
		if length == 1 {
			fmt.Print("Pong\n")

		} else {
			fmt.Print("Pong ", InputValues[1], "\n")
		}

	case length > 1 && InputValues[0] == "Del":

		DeleteKeys(MAp, InputValues[1:])

	case length == 3 && InputValues[0] == "Expire":
		ExpireInt, err := strconv.Atoi(InputValues[2])
		if err != nil {
			fmt.Print("please use correct values for expiry")
			break
		}

		val := AddEXpiry(InputValues[1], ExpireInt, MAp, TTLMAP)
		fmt.Print(val)
	case length == 2 && InputValues[0] == "TTL":
		value := GetTTL(InputValues[1], TTLMAP)
		diff := value.Sub(time.Now())
		seec := diff.Seconds()
		whole := int(seec)
		if whole < 1 {
			fmt.Print("expired")
			break
		}
		fmt.Print("\n", whole, "\n")
	default:
		fmt.Print("no command found\n")
	}

	return ReturnVal

}

func AddEXpiry(val string, Expiry int, RedisMap map[string]any, TTLMAp map[string]time.Time) int {
	timeLimit := time.Now().Add(time.Duration(Expiry) * time.Second)
	TimeDuration := time.Until(timeLimit)
	time.AfterFunc(TimeDuration, func() {
		mu.Lock()
		delete(RedisMap, val)
		mu.Unlock()
	})
	TTLMAp[val] = timeLimit
	if _, ok := RedisMap[val]; ok {
		return 1
	}
	return 0
}

func GetTTL(val string, maps map[string]time.Time) time.Time {
	t := maps[val]
	return t
}

func DeleteKeys(Mape map[string]any, DelVals []string) {

	for _, val := range DelVals {

		delete(Mape, val)
	}
}

func GetFunc(key string, PMap map[string]any) any {
	return PMap[key]
}

//-------------------------------------------

func (app *Application) HandlersFunc(InputValues []string) any {

	var ReturnVal any

	length := len(InputValues)

	switch {

	case length == 2 && InputValues[0] == "GET":
		fmt.Print("this ran incase")
		ReturnVal = GetFunc(InputValues[1], app.RMap)
		fmt.Print("this ->", ReturnVal, "\n")
		return ReturnVal

	case length == 3 && InputValues[0] == "SET":
		app.RMap[InputValues[1]] = InputValues[2]
		ReturnVal = "Ok\n"
		fmt.Print(ReturnVal, "\n")
		return ReturnVal
	case length <= 2 && InputValues[0] == "Ping":
		if length == 1 {
			fmt.Print("Pong\n")
			return "Pong"
		} else {
			fmt.Print("Pong ", InputValues[1], "\n")
			return "Pong" + InputValues[1]
		}

	case length > 1 && InputValues[0] == "Del":

		DeleteKeys(app.RMap, InputValues[1:])
		return "Deleted"
	case length == 3 && InputValues[0] == "Expire":
		ExpireInt, err := strconv.Atoi(InputValues[2])
		if err != nil {
			fmt.Print("please use correct values for expiry -> ", ExpireInt, "<-")
			return "InValid Values"

		}

		val := AddEXpiry(InputValues[1], ExpireInt, app.RMap, app.TTLMAP)
		return val

	case length == 2 && InputValues[0] == "TTL":
		value := GetTTL(InputValues[1], app.TTLMAP)
		diff := value.Sub(time.Now())
		seec := diff.Seconds()
		whole := int(seec)
		if whole < 1 {
			fmt.Print("expired")
			break
		}
		fmt.Print("\n", whole, "\n")
		return whole

	default:
		fmt.Print("no command found\n")
		return "No coomand found"
	}

	return ReturnVal

}

func RespProtocol(arr []string) string {
	var s string
	if len(arr) == 3 && arr[0] == "Set" {
		s = fmt.Sprintf(`*%d\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n`, len(arr), len(arr[0]), arr[0], len(arr[1]), arr[1], len(arr[2]), arr[2])
		return s
	}
	if len(arr) == 2 && arr[0] == "Get" {
		s = fmt.Sprintf(`*%d\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n`, len(arr), len(arr[0]), arr[0], len(arr[1]), arr[1])
	}
	return s
}

func RespParser(s string) []string {
	ValMap := make([]string, 0)
	var TheInde int
	var ValsToRead int
	//var valsreadCounter int
	//THe First Value Of Resp Protocol is always *
	//and we take the value after * , which will be number
	//of entites to read
	if string(s[0]) == "*" {
		for i := 0; i < len(s); i++ {
			if string(s[i]) == `\` && string(s[i+1]) == "r" {
				//we check if the string(i) becomes \ that means the (Number) count is over
				//Then set The index to i , mean upto to what level do we need to read values
				TheInde = i
				break
			}
		}
	}
	//Convert the sring to int meaning "3" -> 3
	cint, err := strconv.Atoi(string(s[1:TheInde]))
	if err != nil {
		fmt.Print(err)
		return ValMap
	}
	//Updating the valsToRead var
	//`*2\r\n$3\r\nGet\r\n$4\r\nn\r\name\r\n`
	s = s[2:]
	for len(s) >= 5 {
		if len(ValMap) == cint {
			break
		}
		num, rs := GetCountParser(s)
		val, sss := ReadUpto(num, rs)
		s = sss
		ValMap = append(ValMap, val)

	}
	ValsToRead = cint
	fmt.Printf("\n Values to read %d \n ", ValsToRead)
	return ValMap
}

func GetCountParser(s string) (int, string) {
	var z int
	var customs string

	if string(s[4]) == "$" {

		customs = s[5:]
	}

	for i := 0; i < len(customs); i++ {
		if string(customs[i]) == `\` {

			parseInt, err := strconv.Atoi(string(customs[:i]))
			if err != nil {
				fmt.Print("error at parsing vals", err)
				return 0, ""
			}
			z = parseInt
			//fmt.Print(customs)
			return z, customs

		}
	}

	return z, customs

}

func ReadUpto(n int, s string) (string, string) {
	//*%d\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n
	var StringToReturn string

	for i := 0; i < len(s); i++ {
		if string(s[i]) == `\` && string(s[i+1]) == "n" {

			s = s[i+2:]

			StringToReturn = s[:n]
			s = s[n:]

			return StringToReturn, s
		}
	}
	s = s[n:]
	return StringToReturn, s
}

//ListenToRequest listens to upcoming reqs over tcp
//and read that data in tcp req until the newline \n

func (app *Application) ListenToRequests(c net.Conn) {

	defer c.Close()
	//buff := make([]byte, 4)
	fmt.Print("c here -> ", &c, "\n")
	//and read that data in tcp req until the newline \n
	data, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		log.Fatal("err ", err)
		return
	}
	//pass the data string to the resp parser
	fmt.Print("\n", "dataaaaaaa-> ", data, "\n")
	arr := RespParser(data)
	fmt.Print("data ->", len(arr))
	//array of string is given to handlersfunc such as (Get name)
	//the the fun will run the logic for given parameters
	val := app.HandlersFunc(arr)
	//the value returned by handlersunc is any so converting it to a string
	ne := fmt.Sprintf("%s", val)
	//then pasting that string to c(net.Conn)
	fmt.Fprintf(c, "%s"+"\n", ne)

	fmt.Print("\n -> data here s", arr, "\n")
}

func Connect() {
	time.Sleep(7 * time.Second)
	conn, err := net.Dial("tcp", ":8000")
	if err != nil {
		log.Fatal("err ", err)
		return
	}
	fmt.Fprintf(conn, `*3\r\n$3\r\nSET\r\n$4\r\nname\r\n$7\r\nZeeshan\r\n`+"\n")
	status, err := bufio.NewReader(conn).ReadString('\n')
	fmt.Print("\ns->", status, "\n")
}
func gConnect() {
	time.Sleep(10 * time.Second)
	conn, err := net.Dial("tcp", ":8000")
	if err != nil {
		log.Fatal("err ", err)
		return
	}
	fmt.Fprintf(conn, `*2\r\n$3\r\nGET\r\n$4\r\nname\r\n`+"\n")
	status, err := bufio.NewReader(conn).ReadString('\n')
	fmt.Print("\ns->", status, "\n")
}
