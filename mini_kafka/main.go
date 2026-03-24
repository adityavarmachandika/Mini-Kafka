package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"models"
	"net"
)

func main() {
	Port := ":4444"

	l, err := net.Listen("tcp4", Port)

	if err != nil{
		log.Fatal(err)
	}
	var AllMsgs []models.Message
	fmt.Print("server started\n")
	for {
		c,err := l.Accept()

		if err!= nil {
			log.Fatal(err)
		}
		go handleconnection(c, &AllMsgs)

	}
}


func handleconnection (c net.Conn, AllMsgs *[]models.Message ){


	for{
		req:=make([]byte,1024)
	
			n,err:=c.Read(req)
		
			if err!=nil{
				if err==io.EOF{
					break;
				}
				log.Fatal(err)
			}
			var InputMsg models.Message
			err=json.Unmarshal(req[:n],&InputMsg)
		
			if err!=nil{
				log.Fatal(err)
			}
			*AllMsgs=append(*AllMsgs,InputMsg)
			fmt.Println(*AllMsgs)
	}

	// if strings.HasPrefix(InputMsg,"PRODUCER"){


	// 	msg:=strings.TrimPrefix(InputMsg,"PRODUCER")
	// 	*AllMsgs = append(*AllMsgs, msg)
	// 	for _,m := range *AllMsgs{
	// 		fmt.Println(m+"\n")
	// 	}
	// 	c.Write([]byte("Ack from server"))

		
	// }else if strings.HasPrefix(InputMsg,"CONSUMER"){
	// 	for _,m := range *AllMsgs{
	// 		c.Write([]byte(m+"\n"))
	// 	}
	// }

	fmt.Println("serving ", c.RemoteAddr() )
	c.Close()
}