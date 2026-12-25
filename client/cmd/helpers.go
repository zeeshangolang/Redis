package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
)

func GetC(key string) (string, error) {

	nkey := fmt.Sprintf(`*2\r\n$3\r\nGet\r\n$%d\r\n%s\r\n`, len(key), key)

	output, err := Connect(nkey)
	if err != nil {
		return "", err
	}

	return output, nil
}

func PingC() (string, error) {
	nkey := `*1\r\n$4\r\nPing\r\n`
	output, err := Connect(nkey)
	if err != nil {
		log.Fatal(err)
		return "", err
	}
	return output, nil
}

func SetC(key, val string) (string, error) {

	nkey := fmt.Sprintf(`*3\r\n$3\r\nSet\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n`, len(key), key, len(val), val)

	output, err := Connect(nkey)
	if err != nil {
		return "", err
	}

	return output, nil
}

func ExpireKeyC(key, time string) (string, error) {
	nkey := fmt.Sprintf(`*3\r\n$6\r\nExpire\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n`, len(key), key, len(time), time)
	output, err := Connect(nkey)
	if err != nil {
		return "", err
	}

	return output, nil
}

func TTLC(key string) (string, error) {
	nkey := fmt.Sprintf(`*2\r\n$3\r\nTTL\r\n$%d\r\n%s\r\n`, len(key), key)
	output, err := Connect(nkey)
	if err != nil {
		return "", err
	}

	return output, nil
}

func Connect(key string) (string, error) {
	conn, err := net.Dial("tcp", ":8000")
	if err != nil {
		log.Fatal(err)
		return "", errors.New("error at dialing\r")
	}
	fmt.Fprintf(conn, "%s"+"\n", key)
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", errors.New("error at reading")
	}

	return status, nil

}
