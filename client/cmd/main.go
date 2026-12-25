package main

import (
	"fmt"
	"time"
)

func main() {

	fmt.Print("server started")
	time.Sleep(2 * time.Second)
	fmt.Print("after 2 sec0")
	val, err := PingC()
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print("val:", val)
	time.Sleep(2 * time.Second)
	val, err = SetC("myname", "zz")
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print("\nval:", val, "\n")
	time.Sleep(2 * time.Second)
	val, err = GetC("myname")
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print("\nval:", val, "\n")
	time.Sleep(2 * time.Second)
	val, err = ExpireKeyC("myname", "50")
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print("\nval:", val, "\n")
	time.Sleep(3 * time.Second)
	val, err = TTLC("myname")
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print("\nval:", val, "\n")

}
